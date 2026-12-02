package dispatch

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/JimWen/secfabric/internal/metastore"
	"maps"
	"strings"
	"unicode/utf8"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

type matchedRule struct {
	rule  Rule
	match Match
}

func (s *Service) Preview(ctx context.Context, req Request) (Response, error) {
	ctx = context.WithValue(ctx, assetRequestKey{}, (*assetRequest)(nil))
	matches, err := s.matchRules(ctx, req)
	out := Response{Matches: []Match{}, Warnings: []AssignmentWarning{}}
	if err != nil {
		return out, err
	}
	seen := map[int64]bool{}
	for _, m := range matches {
		if !seen[m.rule.ID] {
			warnings, err := s.previewAssignments(ctx, m)
			if err != nil {
				return out, err
			}
			out.Warnings = append(out.Warnings, warnings...)
			seen[m.rule.ID] = true
		}
		out.Matches = append(out.Matches, m.match)
	}
	return out, err
}
func (s *Service) previewAssignments(ctx context.Context, m matchedRule) ([]AssignmentWarning, error) {
	var warnings []AssignmentWarning
	err := s.withDispatcher(ctx, func(tx *gorm.DB, p *rbac.Principal) error {
		var err error
		warnings, err = validateRuleAssignments(ctx, tx, p, m.rule, nil)
		if err != nil {
			return err
		}
		_, err = validateRuleAssignments(ctx, tx, p, m.rule, m.match.Ticket)
		return err
	})
	return warnings, err
}
func (s *Service) Execute(ctx context.Context, req Request) (Response, error) {
	ctx = withAssetRequest(ctx)
	out := Response{Matches: []Match{}, Warnings: []AssignmentWarning{}}
	req.Reason = strings.TrimSpace(req.Reason)
	if utf8.RuneCountInString(req.Reason) < 4 || len(req.Reason) > 4096 {
		return out, metastore.Error(400, "SF_GUARD_REASON", "Reason must contain at least four characters and at most 4096 bytes")
	}
	if len(req.IdempotencyKey) > 256 {
		return out, auth.Invalid("Idempotency key must contain at most 256 bytes")
	}
	matches, err := s.matchRules(ctx, req)
	if err != nil {
		return out, err
	}
	row, err := normalizeEvent(req)
	if err != nil {
		return out, err
	}
	requestKey := req.IdempotencyKey
	if requestKey == "" {
		requestKey = hashValue(row)
	}
	for _, m := range matches {
		m.match.Ticket["reason"] = req.Reason
		result, e := s.dispatchEvent(ctx, m.rule, m.match, requestKey)
		if e != nil {
			return out, e
		}
		out.Matches = append(out.Matches, result)
	}
	return out, nil
}
func (s *Service) matchRules(ctx context.Context, req Request) ([]matchedRule, error) {
	row, err := normalizeEvent(req)
	if err != nil {
		return nil, err
	}
	var rules []model.DispatchRule
	err = s.withDispatcher(ctx, func(tx *gorm.DB, _ *rbac.Principal) error {
		return tx.Where("enabled = ? AND rule_type = ?", true, "event").Order("sort_order, id").Find(&rules).Error
	})
	if err != nil {
		return nil, err
	}
	out := []matchedRule{}
	for _, saved := range rules {
		r, e := decodeRule(saved)
		if e != nil {
			return nil, e
		}
		if r.Kind != req.Kind {
			continue
		}
		matches, hit, e := s.matchRule(ctx, r, row)
		if e != nil {
			return nil, e
		}
		out = append(out, matches...)
		if hit && !r.ContinueMatching {
			break
		}
	}
	devices := map[int64]bool{}
	for _, match := range out {
		devices[match.match.DeviceID] = true
	}
	for i := range out {
		out[i].match.batchSize = len(devices)
	}
	return out, nil
}
func (s *Service) matchRule(ctx context.Context, r Rule, event map[string]any) ([]matchedRule, bool, error) {
	row := maps.Clone(event)
	enrichmentMethod, enrichmentError := s.enrich(ctx, r, row)
	matcher, err := filter.Compile(r.Filter, ruleFields(r.Kind))
	if err != nil {
		return nil, false, auth.Invalid("Stored dispatch filter is invalid")
	}
	if !matcher.Match(row) {
		return nil, false, nil
	}
	ticket, key, err := renderTicket(r, row)
	if err != nil {
		return nil, false, err
	}
	devices, err := s.ticketDevices(ctx, r)
	if err != nil {
		return nil, false, err
	}
	if len(devices) == 0 {
		return nil, false, auth.Invalid("No authorized ITSM devices support this rule")
	}
	packages, err := query.Packages(s.db.WithContext(ctx))
	if err != nil {
		return nil, false, err
	}
	out := make([]matchedRule, 0, len(devices))
	for _, d := range devices {
		out = append(out, matchedRule{r, Match{RuleID: r.ID, RuleName: r.Name, DeviceID: d.ID, DeviceName: d.Name, DeviceVendor: packages[d.PackageName+"@"+d.PackageVersion].Vendor, Ticket: maps.Clone(ticket), DedupKey: key, Result: "preview", EnrichmentError: enrichmentError, EnrichmentMethod: enrichmentMethod}})
	}
	return out, true, nil
}
func (s *Service) withDispatcher(ctx context.Context, fn func(*gorm.DB, *rbac.Principal) error) error {
	return s.auth.WithActor(ctx, rbac.DispatchExecute, false, func(tx *gorm.DB, p *rbac.Principal) error {
		if !p.Permissions.Has(rbac.ChangeCreate) {
			return auth.Forbidden()
		}
		return fn(tx, p)
	})
}
func (s *Service) targetDevices(ctx context.Context, selector query.Selector, capabilityID string) ([]model.Device, error) {
	var devices []model.Device
	err := s.withDispatcher(ctx, func(tx *gorm.DB, p *rbac.Principal) error {
		rows, e := query.Select(tx, p.Scope, selector)
		if e != nil {
			return e
		}
		devices, e = capableDevices(tx, rows, capabilityID)
		return e
	})
	return devices, err
}
func capableDevices(tx *gorm.DB, rows []model.Device, capabilityID string) ([]model.Device, error) {
	packages, err := query.Packages(tx)
	if err != nil {
		return nil, err
	}
	var bindings []model.PackageBinding
	if err = tx.Where("capability = ?", capabilityID).Find(&bindings).Error; err != nil {
		return nil, err
	}
	supported := map[int64]bool{}
	for _, b := range bindings {
		supported[b.PackageID] = true
	}
	out := []model.Device{}
	for _, d := range rows {
		if p, ok := packages[d.PackageName+"@"+d.PackageVersion]; ok && supported[p.ID] {
			out = append(out, d)
		}
	}
	return out, nil
}
func (s *Service) enrich(ctx context.Context, r Rule, row map[string]any) (string, string) {
	if !hasSelector(r.CMDB) {
		return "", ""
	}
	inputs := []map[string]any{}
	for _, field := range []string{"host_ip", "src_ip", "dst_ip"} {
		if ip, ok := row[field].(string); ok && ip != "" {
			inputs = append(inputs, map[string]any{"ip": ip})
			break
		}
	}
	if name, ok := row["host_name"].(string); ok && strings.TrimSpace(name) != "" {
		inputs = append(inputs, map[string]any{"hostname": name})
	}
	if len(inputs) == 0 {
		return "", ""
	}
	devices, err := s.targetDevices(ctx, r.CMDB, "asset.lookup")
	if err != nil || len(devices) == 0 {
		return "", "SF_ASSET_LOOKUP_UNAVAILABLE"
	}
	identity, devices, err := s.assetIdentity(ctx, devices)
	if err != nil {
		return "", "SF_ASSET_LOOKUP_FAILED"
	}
	if len(devices) == 0 {
		return "", "SF_ASSET_LOOKUP_UNAVAILABLE"
	}
	ids := make([]int64, 0, len(devices))
	for _, d := range devices {
		ids = append(ids, d.ID)
	}
	for _, input := range inputs {
		hit, code := applyAsset(row, s.cachedAsset(ctx, assetLookupKey(identity, devices, input), ids, input))
		if code != "" {
			return "", code
		}
		if hit {
			for method := range input {
				return method, ""
			}
		}
	}
	return "", "SF_ASSET_LOOKUP_EMPTY"
}
func enrichResult(row map[string]any, result query.Result) bool {
	data, ok := result.Data.(map[string]any)
	if !ok {
		return false
	}
	items, ok := data["items"].([]any)
	if !ok || len(items) == 0 {
		return false
	}
	asset, ok := items[0].(map[string]any)
	if !ok {
		return false
	}
	for key, typ := range assetFields {
		value, exists := asset[key]
		if exists && datakind.ValidValue(typ, value) {
			row["asset."+key] = value
		}
	}
	row["asset.source_device_id"] = result.DeviceID
	return true
}
func hashValue(v any) string {
	data, _ := json.Marshal(v)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
func principalID(p *rbac.Principal) int64 {
	if p.Kind == rbac.KindToken {
		return p.TokenID
	}
	if p.Kind == rbac.KindUser {
		return p.UserID
	}
	return p.SessionID
}
func requestHash(r Rule, m Match, p *rbac.Principal, key string) string {
	return hashValue([]any{r.ID, m.DeviceID, m.DedupKey, p.Kind, principalID(p), key})
}
func gateName(r Rule, m Match) string {
	return "dispatch:" + hashValue(fmt.Sprintf("%d:%d:%s", r.ID, m.DeviceID, m.DedupKey))
}
