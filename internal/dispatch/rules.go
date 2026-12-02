package dispatch

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

func decodeRule(row model.DispatchRule) (Rule, error) {
	var rule Rule
	if err := json.Unmarshal([]byte(row.Config), &rule); err != nil {
		return Rule{}, auth.SafeError(err)
	}
	rule.ID, rule.Name, rule.Enabled, rule.Order, rule.Type = row.ID, row.Name, row.Enabled, int(row.SortOrder), row.RuleType
	rule.CreatedAt, rule.UpdatedAt = row.CreatedAt, row.UpdatedAt
	rule.Warnings = []AssignmentWarning{}
	return rule, nil
}
func (s *Service) ListRules(ctx context.Context, page, pageSize int) (metastore.Page[Rule], error) {
	items := []Rule{}
	err := s.auth.WithActor(ctx, rbac.DispatchRead, false, func(tx *gorm.DB, p *rbac.Principal) error {
		var rows []model.DispatchRule
		if err := tx.Order("sort_order, id").Find(&rows).Error; err != nil {
			return err
		}
		for _, row := range rows {
			rule, err := decodeRule(row)
			if err != nil {
				return err
			}
			if err := s.ruleMetadata(ctx, tx, p, &rule); err != nil {
				return err
			}
			items = append(items, rule)
		}
		return nil
	})
	if err != nil {
		return metastore.Page[Rule]{}, err
	}
	return metastore.Paginate(items, page, pageSize)
}
func (s *Service) GetRule(ctx context.Context, id int64) (Rule, error) {
	var out Rule
	err := s.auth.WithActor(ctx, rbac.DispatchRead, false, func(tx *gorm.DB, p *rbac.Principal) error {
		var row model.DispatchRule
		if err := tx.First(&row, id).Error; err != nil {
			return metastore.Lookup(err)
		}
		var err error
		out, err = decodeRule(row)
		if err != nil {
			return err
		}
		return s.ruleMetadata(ctx, tx, p, &out)
	})
	return out, err
}
func (s *Service) SaveRule(ctx context.Context, id int64, rule Rule) (Rule, error) {
	var out Rule
	err := s.auth.WithActor(ctx, rbac.DispatchWrite, false, func(tx *gorm.DB, p *rbac.Principal) error {
		if id < 0 {
			return auth.Invalid("Rule ID must be nonnegative")
		}
		if rule.Kind == "" {
			rule.Kind = "event"
		}
		if rule.Type == "" {
			rule.Type = "event"
		}
		if err := ValidateRule(rule); err != nil {
			return err
		}
		if id > 0 {
			var existing model.DispatchRule
			if err := tx.First(&existing, id).Error; err != nil {
				return metastore.Lookup(err)
			}
			previous, err := decodeRule(existing)
			if err != nil {
				return err
			}
			if err := ruleInScope(tx, p.Scope, previous); err != nil {
				return err
			}
		}
		if err := ruleInScope(tx, p.Scope, rule); err != nil {
			return err
		}
		if _, err := validateRuleTargets(ctx, tx, p, rule); err != nil {
			return err
		}
		warnings, err := validateRuleAssignments(ctx, tx, p, rule, nil)
		if err != nil {
			return err
		}
		row, action, err := s.writeRule(tx, id, rule)
		if err != nil {
			return err
		}
		out, err = decodeRule(row)
		if err != nil {
			return err
		}
		if err := s.ruleMetadata(ctx, tx, p, &out); err != nil {
			return err
		}
		out.Warnings = warnings
		return metastore.Audit(ctx, tx, p, action, "dispatch_rule", row.ID, "success", map[string]any{"name": row.Name, "enabled": row.Enabled})
	})
	return out, err
}
func (s *Service) writeRule(tx *gorm.DB, id int64, rule Rule) (model.DispatchRule, string, error) {
	row := model.DispatchRule{CreatedAt: s.now()}
	action := "dispatch.rule.created"
	if id == 0 && rule.Order == 0 && !rule.OrderSpecified {
		var last int64
		if err := tx.Model(&model.DispatchRule{}).Select("COALESCE(MAX(sort_order), -1)").Scan(&last).Error; err != nil {
			return row, "", err
		}
		rule.Order = int(last) + 1
	}
	if id > 0 {
		if err := tx.First(&row, id).Error; err != nil {
			return row, "", metastore.Lookup(err)
		}
		action = "dispatch.rule.updated"
	}
	row.Name, row.Enabled, row.SortOrder, row.RuleType = rule.Name, rule.Enabled, int64(rule.Order), rule.Type
	rule.TargetDevices = nil
	rule.Warnings = nil
	rule.Hits24h, rule.Failures24h = 0, 0
	row.Config, row.UpdatedAt = metastore.JSON(rule), s.now()
	if err := tx.Save(&row).Error; err != nil {
		return row, "", err
	}
	return row, action, nil
}
func (s *Service) DeleteRule(ctx context.Context, id int64) error {
	return s.auth.WithActor(ctx, rbac.DispatchWrite, false, func(tx *gorm.DB, p *rbac.Principal) error {
		var row model.DispatchRule
		if err := tx.First(&row, id).Error; err != nil {
			return metastore.Lookup(err)
		}
		existing, err := decodeRule(row)
		if err != nil {
			return err
		}
		if err := ruleInScope(tx, p.Scope, existing); err != nil {
			return err
		}
		if err := tx.Delete(&row).Error; err != nil {
			return err
		}
		return metastore.Audit(ctx, tx, p, "dispatch.rule.deleted", "dispatch_rule", id, "success", nil)
	})
}
func (s *Service) Reorder(ctx context.Context, ids []int64) error {
	return s.auth.WithActor(ctx, rbac.DispatchWrite, false, func(tx *gorm.DB, p *rbac.Principal) error {
		if !p.Scope.All {
			return auth.Forbidden()
		}
		var existing []int64
		if err := tx.Model(&model.DispatchRule{}).Pluck("id", &existing).Error; err != nil {
			return err
		}
		if !sameRuleIDs(existing, ids) {
			return auth.Invalid("Order must include every current rule ID exactly once")
		}
		for order, id := range ids {
			if err := tx.Model(&model.DispatchRule{}).Where("id = ?", id).Updates(map[string]any{"sort_order": order, "updated_at": s.now()}).Error; err != nil {
				return err
			}
		}
		return metastore.Audit(ctx, tx, p, "dispatch.rule.reordered", "dispatch_rule", 0, "success", map[string]any{"ids": ids})
	})
}
func ruleInScope(tx *gorm.DB, scope rbac.Scope, r Rule) error {
	if scope.All {
		return nil
	}
	if err := selectorInScope(tx, scope, r.Target); err != nil {
		return err
	}
	if hasSelector(r.CMDB) {
		if err := selectorInScope(tx, scope, r.CMDB); err != nil {
			return err
		}
	}
	return nil
}

func selectorInScope(tx *gorm.DB, scope rbac.Scope, target query.Selector) error {
	if len(target.DeviceIDs) > 0 {
		if _, err := query.Select(tx, scope, query.Selector{DeviceIDs: target.DeviceIDs}); err != nil {
			return err
		}
	}
	allMatched, err := query.Select(tx, rbac.Scope{All: true}, target)
	if err != nil {
		return err
	}
	for _, d := range allMatched {
		labels := map[string]string{}
		_ = json.Unmarshal([]byte(d.Labels), &labels)
		if !scope.Matches(labels) {
			return auth.Forbidden()
		}
	}
	if len(target.Labels) > 0 {
		selector := &rbac.Selector{Labels: make(map[string][]string, len(target.Labels))}
		for k, v := range target.Labels {
			selector.Labels[k] = []string{v}
		}
		if !scope.Contains(selector) {
			return auth.Forbidden()
		}
	}
	return nil
}
func sameRuleIDs(existing, requested []int64) bool {
	if len(existing) != len(requested) {
		return false
	}
	remaining := make(map[int64]bool, len(existing))
	for _, id := range existing {
		remaining[id] = true
	}
	for _, id := range requested {
		if !remaining[id] {
			return false
		}
		delete(remaining, id)
	}
	return true
}

func (s *Service) ruleMetadata(ctx context.Context, tx *gorm.DB, p *rbac.Principal, r *Rule) error {
	targets, err := targetMetadata(ctx, tx, p.Scope, r.Target)
	if err != nil {
		var safe *auth.Error
		if !errors.As(err, &safe) || safe.Status != 403 {
			return err
		}
		targets = []TargetDevice{}
	}
	r.TargetDevices = targets
	records, err := dispatchRecordScope(tx, p.Scope)
	if err != nil {
		return err
	}
	since := s.now().Add(-24 * time.Hour)
	if err = records.Where("rule_id = ? AND created_at >= ?", r.ID, since).Count(&r.Hits24h).Error; err != nil {
		return err
	}
	records, err = dispatchRecordScope(tx, p.Scope)
	if err != nil {
		return err
	}
	return records.Where("rule_id = ? AND created_at >= ? AND result IN ?", r.ID, since, []string{"failed", "blocked"}).Count(&r.Failures24h).Error
}
