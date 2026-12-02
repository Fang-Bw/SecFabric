package change

import (
	"crypto/sha256"
	"encoding/hex"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"errors"
	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/capability"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/schema"
	"golang.org/x/net/idna"
	"gorm.io/gorm"
)

func guard(code, message string) error { return metastore.Error(400, code, message) }

var domainPart = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

func domain(raw string) (string, bool) {
	ascii, err := idna.Lookup.ToASCII(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), "."))
	if err != nil || len(ascii) > 253 || ascii == "" {
		return "", false
	}
	for _, part := range strings.Split(ascii, ".") {
		if !domainPart.MatchString(part) {
			return "", false
		}
	}
	return ascii, true
}
func prefix(raw string) (netip.Prefix, error) {
	if a, e := netip.ParseAddr(raw); e == nil {
		a = a.Unmap()
		return netip.PrefixFrom(a, a.BitLen()), nil
	}
	p, e := netip.ParsePrefix(raw)
	if e != nil {
		return p, e
	}
	if p.Addr().Is4In6() {
		if p.Bits() < 96 {
			return netip.Prefix{}, auth.Invalid("Invalid mapped prefix")
		}
		p = netip.PrefixFrom(p.Addr().Unmap(), p.Bits()-96)
	}
	return p.Masked(), nil
}
func overlapsAny(p netip.Prefix, values []string) bool {
	for _, value := range values {
		if p.Overlaps(netip.MustParsePrefix(value)) {
			return true
		}
	}
	return false
}
func validateIP(raw string, allow bool, p *rbac.Principal) (string, error) {
	target, e := prefix(raw)
	if e != nil || target.Bits() == 0 {
		return "", guard("SF_GUARD_TARGET", "Target must be a specific valid IP address or prefix")
	}
	forbidden := []string{"0.0.0.0/8", "127.0.0.0/8", "169.254.0.0/16", "224.0.0.0/4", "240.0.0.0/4", "::/128", "::1/128", "ff00::/8", "fe80::/10"}
	if overlapsAny(target, forbidden) {
		return "", guard("SF_GUARD_TARGET", "Target includes an unspecified, loopback, multicast, link-local or reserved address")
	}
	if overlapsAny(target, []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"}) && (!allow || !p.Permissions.Has(rbac.ChangeInternalTarget)) {
		return "", guard("SF_GUARD_TARGET", "Private targets require allowInternal and change:internal_target permission")
	}
	if !strings.Contains(raw, "/") {
		return target.Addr().String(), nil
	}
	return target.String(), nil
}
func protected(tx *gorm.DB, targets []capability.Target) error {
	var rows []model.ProtectedTarget
	if err := tx.Find(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		if protectedMatch(row, targets) {
			return &auth.Error{Status: 400, Code: "SF_GUARD_PROTECTED", Message: "Target overlaps an entry in the protection list", Details: map[string]any{"kind": row.Kind, "value": row.Value, "reason": row.Reason}}
		}
	}
	return nil
}
func protectedMatch(row model.ProtectedTarget, targets []capability.Target) bool {
	if row.Kind == "domain" {
		protected, ok := domain(row.Value)
		if !ok {
			return true
		}
		for _, target := range targets {
			if target.Kind != "domain" && target.Kind != "host" {
				continue
			}
			raw := strings.TrimSpace(target.Value)
			if strings.HasPrefix(raw, "*.") {
				raw = raw[2:]
			}
			normalized, ok := domain(raw)
			if !ok {
				normalized = strings.TrimSuffix(strings.ToLower(raw), ".")
			}
			if normalized == protected || strings.HasSuffix(normalized, "."+protected) || strings.HasSuffix(protected, "."+normalized) {
				return true
			}
		}
		return false
	}
	p, err := prefix(row.Value)
	if err != nil {
		return true
	}
	for _, target := range targets {
		if target.Kind == "opaque" || target.Kind == "domain" {
			continue
		}
		q, err := prefix(target.Value)
		if err == nil && p.Overlaps(q) {
			return true
		}
	}
	return false
}
func targetsFor(def capability.Definition, input map[string]any, normalize func(string, string) (string, error)) ([]capability.Target, error) {
	targets, err := capability.MapTargets(def.Input, input, normalize)
	var safe *auth.Error
	if errors.As(err, &safe) {
		return nil, err
	}
	if err != nil || len(targets) == 0 {
		return nil, guard("SF_GUARD_TARGET", "Mutation requires valid annotated target values")
	}
	return targets, nil
}
func (s *Service) normalize(tx *gorm.DB, p *rbac.Principal, r Request, config Settings) (Request, error) {
	r.Reason = strings.TrimSpace(r.Reason)
	if utf8.RuneCountInString(r.Reason) < 4 || len(r.Reason) > 4096 {
		return r, guard("SF_GUARD_REASON", "Reason must contain at least four characters and at most 4096 bytes")
	}
	def, _, err := registry.LookupCapability(tx, r.Capability)
	if err != nil {
		return r, err
	}
	if def.Kind != "mutation" {
		return r, auth.Invalid("Change requires a mutation capability")
	}
	input := map[string]any{}
	for k, v := range r.Input {
		input[k] = v
	}
	props, _ := def.Input["properties"].(map[string]any)
	if _, ok := props["reason"]; ok {
		input["reason"] = r.Reason
	}
	defaults, err := schema.Defaults(def.Input, input)
	if err != nil {
		return r, auth.Invalid("Capability input defaults are invalid")
	}
	input, ok := defaults.(map[string]any)
	if !ok {
		return r, auth.Invalid("Capability input must be an object")
	}
	r.Input = input
	if raw, ok := input["allowInternal"].(bool); ok {
		r.AllowInternal = r.AllowInternal || raw
		delete(input, "allowInternal")
	}
	if capability.IsCollaboration(r.Capability) {
		if r.TTL != "" || input["ttl"] != nil {
			return r, guard("SF_GUARD_TTL", "Collaboration capabilities do not support automatic rollback TTL")
		}
	} else if err := normalizeDeviceGuards(tx, p, &r, def, config); err != nil {
		return r, err
	}
	normalized, err := runner.Input(def, input)
	if err != nil {
		return r, metastore.Error(400, "SF_INPUT_INVALID", "Capability input failed schema validation")
	}
	r.Input = normalized.(map[string]any)
	if len(r.IdempotencyKey) > 256 {
		return r, auth.Invalid("Idempotency key must not exceed 256 bytes")
	}
	return r, nil
}

// Device-only guards never interpret ticket identifiers or text as targets.
func normalizeDeviceGuards(tx *gorm.DB, p *rbac.Principal, r *Request, def capability.Definition, config Settings) error {
	input := r.Input
	props, _ := def.Input["properties"].(map[string]any)
	targets, err := targetsFor(def, input, func(kind, value string) (string, error) {
		if _, e := targetRiskReason(capability.Target{Kind: kind, Value: strings.TrimSpace(value)}, config.Guards); e != nil {
			return "", e
		}
		return normalizeTarget(kind, value, r.AllowInternal, p)
	})
	if err != nil {
		return err
	}
	if err := protected(tx, targets); err != nil {
		return err
	}
	r.targets = targets
	r.riskReasons, err = targetRisk(targets, config.Guards)
	if err != nil {
		return err
	}
	ttl := r.TTL
	if ttl == "" {
		ttl, _ = input["ttl"].(string)
	}
	if ttl == "" && (strings.HasPrefix(r.Capability, "network.block_") || r.Capability == "host.isolate") {
		ttl = "24h"
	}
	if ttl != "" {
		d, e := time.ParseDuration(ttl)
		if e != nil || d <= 0 || d > time.Duration(config.MaxTTLHours)*time.Hour {
			return guard("SF_GUARD_TTL", "TTL must be positive and within the configured maximum")
		}
		r.TTL = d.String()
		if _, ok := props["ttl"]; ok {
			input["ttl"] = r.TTL
		}
	}
	return nil
}
func actorID(p *rbac.Principal) int64 {
	if p.Kind == rbac.KindToken {
		return p.TokenID
	}
	return p.UserID
}
func (s *Service) rate(tx *gorm.DB, p *rbac.Principal, capability string, dispatchGenerated bool, c Settings) error {
	limit, window := c.RateLimit, c.RateWindowSeconds
	message := "Change rate limit reached for this caller and capability"
	if dispatchGenerated {
		limit, window = c.DispatchRateLimit, c.DispatchRateWindowSeconds
		message = "Dispatch rate limit reached for this caller and capability"
	}
	var count int64
	kinds := []string{p.Kind}
	if p.Kind == rbac.KindSession || p.Kind == rbac.KindUser {
		kinds = []string{rbac.KindSession, rbac.KindUser}
	}
	err := tx.Model(&model.Change{}).Where("requester_kind IN ? AND requester_id = ? AND capability = ? AND dispatch_generated = ? AND created_at > ?", kinds, actorID(p), capability, dispatchGenerated, s.now().Add(-time.Duration(window)*time.Second)).Count(&count).Error
	if err != nil {
		return err
	}
	if count >= int64(limit) {
		return guard("SF_GUARD_RATE", message)
	}
	return nil
}
func idempotency(r Request, rows []model.Device) string {
	if r.IdempotencyKey != "" {
		return r.IdempotencyKey
	}
	ids := []int64{}
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	sum := sha256.Sum256([]byte(metastore.JSON(map[string]any{"capability": r.Capability, "input": r.Input, "devices": ids})))
	return hex.EncodeToString(sum[:])
}

func normalizeTarget(kind, value string, allow bool, p *rbac.Principal) (string, error) {
	value = strings.TrimSpace(value)
	if kind == "opaque" {
		return value, nil
	}
	_, parseErr := prefix(value)
	if (kind == "ip" || kind == "host") && strings.Contains(value, "/") || kind == "cidr" && !strings.Contains(value, "/") {
		return "", guard("SF_GUARD_TARGET", "Target does not match its annotated address type")
	}
	if kind == "ip" || kind == "cidr" || kind == "ip-or-cidr" || kind == "host" && parseErr == nil {
		return validateIP(value, allow, p)
	}
	normalized, valid := domain(value)
	if !valid || normalized == "localhost" || strings.HasSuffix(normalized, ".localhost") {
		return "", guard("SF_GUARD_TARGET", "Target must be a valid domain or host")
	}
	if _, err := prefix(normalized); err == nil {
		if kind == "domain" {
			return "", guard("SF_GUARD_TARGET", "Domain targets must not be IP literals")
		}
		return validateIP(normalized, allow, p)
	}
	return normalized, nil
}

func targetRisk(targets []capability.Target, guards PrefixGuards) ([]string, error) {
	reasons := []string{}
	for _, target := range targets {
		reason, err := targetRiskReason(target, guards)
		if err != nil {
			return nil, err
		}
		if reason != "" && !slices.Contains(reasons, reason) {
			reasons = append(reasons, reason)
		}
	}
	return reasons, nil
}
func targetRiskReason(target capability.Target, guards PrefixGuards) (string, error) {
	if target.Kind == "opaque" {
		return "opaque_target", nil
	}
	if target.Kind == "domain" || !strings.Contains(target.Value, "/") {
		return "", nil
	}
	p, err := prefix(target.Value)
	if err != nil {
		return "", guard("SF_GUARD_TARGET", "Invalid target prefix")
	}
	reject, escalate := guards.RejectPrefixV6, guards.EscalatePrefixV6
	if p.Addr().Is4() {
		reject, escalate = guards.RejectPrefixV4, guards.EscalatePrefixV4
	}
	if p.Bits() < reject {
		family := "IPv6"
		if p.Addr().Is4() {
			family = "IPv4"
		}
		return "", &auth.Error{Status: 400, Code: "SF_GUARD_TARGET_BROAD", Message: "Target network exceeds the configured width limit", Details: map[string]any{"target": target.Value, "prefix": p.Bits(), "rejectPrefix": reject, "escalatePrefix": escalate, "family": family}}
	}
	if p.Bits() < escalate {
		return "broad_prefix", nil
	}
	return "", nil
}

func guardsFor(id string) []string {
	if capability.IsCollaboration(id) {
		return []string{"rate", "reason", "scope", "batch_size"}
	}
	return []string{"target", "protection", "ttl", "rate", "reason", "scope"}
}
