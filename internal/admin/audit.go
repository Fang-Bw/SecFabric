package admin

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/audit"
	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

type AuditEvent struct {
	ID           int64           `json:"id"`
	TS           time.Time       `json:"ts"`
	ActorKind    string          `json:"actorKind"`
	ActorID      int64           `json:"actorId"`
	ActorName    string          `json:"actorName"`
	Action       string          `json:"action"`
	ResourceKind string          `json:"resourceKind"`
	ResourceID   string          `json:"resourceId"`
	Result       string          `json:"result"`
	Detail       json.RawMessage `json:"detail"`
	IP           string          `json:"ip"`
	RequestID    string          `json:"requestId"`
	PrevHash     string          `json:"prevHash"`
	Hash         string          `json:"hash"`
}

func (s *Service) Audit(ctx context.Context, filter AuditFilter) (Page[AuditEvent], error) {
	input, err := normalizeList(filter.ListInput)
	if err != nil {
		return Page[AuditEvent]{}, err
	}
	if filter.From != nil && filter.To != nil && filter.From.After(*filter.To) {
		return Page[AuditEvent]{}, auth.Invalid("Audit start time must not be after end time")
	}
	result := newPage[AuditEvent](input)
	err = s.auth.WithActor(ctx, rbac.AuditRead, false, func(tx *gorm.DB, p *rbac.Principal) error {
		query := filterAudit(tx.Model(&model.AuditLog{}), filter)
		if err := query.Count(&result.Total).Error; err != nil {
			return err
		}
		var rows []model.AuditLog
		if err := query.Order("id DESC").Limit(input.PageSize).Offset((input.Page - 1) * input.PageSize).Find(&rows).Error; err != nil {
			return err
		}
		for _, row := range rows {
			result.Items = append(result.Items, AuditEvent{row.ID, row.TS, row.ActorKind, row.ActorID, row.ActorName, row.Action, row.ResourceKind, row.ResourceID, row.Result, json.RawMessage(row.Detail), row.IP, row.RequestID, row.PrevHash, row.Hash})
		}
		return nil
	})
	return result, err
}
func filterAudit(query *gorm.DB, filter AuditFilter) *gorm.DB {
	if filter.From != nil {
		query = query.Where("ts >= ?", filter.From.UTC())
	}
	if filter.To != nil {
		query = query.Where("ts <= ?", filter.To.UTC())
	}
	if filter.ActorName != "" {
		pattern := "%" + strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(filter.ActorName) + "%"
		query = query.Where("LOWER(actor_name) LIKE LOWER(?) ESCAPE '!'", pattern)
	}
	if filter.ActorID != nil {
		query = query.Where("actor_id = ?", *filter.ActorID)
	}
	if filter.Action != "" {
		query = query.Where("action = ?", filter.Action)
	}
	if filter.ResourceKind != "" {
		query = query.Where("resource_kind = ?", filter.ResourceKind)
	}
	if filter.ResourceID != "" {
		query = query.Where("resource_id = ?", filter.ResourceID)
	}
	return query
}
func (s *Service) VerifyAudit(ctx context.Context) (audit.Verification, error) {
	if err := s.auth.WithActor(ctx, rbac.AuditRead, false, func(tx *gorm.DB, p *rbac.Principal) error {
		return nil
	}); err != nil {
		return audit.Verification{}, err
	}
	// Run full-chain verification outside the global identity write lock inside
	// a read-only REPEATABLE READ snapshot transaction.
	var result audit.Verification
	err := s.auth.ReadSnapshot(ctx, func(tx *gorm.DB) error {
		var verifyErr error
		result, verifyErr = audit.New(tx).Verify(ctx)
		return verifyErr
	})
	return result, err
}
