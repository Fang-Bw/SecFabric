package change

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PrefixGuards struct {
	EscalatePrefixV4 int `json:"escalatePrefixV4"`
	RejectPrefixV4   int `json:"rejectPrefixV4"`
	EscalatePrefixV6 int `json:"escalatePrefixV6"`
	RejectPrefixV6   int `json:"rejectPrefixV6"`
}

func (g PrefixGuards) valid() bool {
	return g.RejectPrefixV4 >= 0 && g.EscalatePrefixV4 >= g.RejectPrefixV4 && g.EscalatePrefixV4 <= 32 && g.RejectPrefixV6 >= 0 && g.EscalatePrefixV6 >= g.RejectPrefixV6 && g.EscalatePrefixV6 <= 128
}

type Settings struct {
	DispatchRateLimit         int          `json:"dispatchRateLimit"`
	DispatchRateWindowSeconds int          `json:"dispatchRateWindowSeconds"`
	Guards                    PrefixGuards `json:"guards"`
	MaxTTLHours               int          `json:"maxTTLHours"`
	RateLimit                 int          `json:"rateLimit"`
	RateWindowSeconds         int          `json:"rateWindowSeconds"`
	BatchThreshold            int          `json:"batchThreshold"`
	ApprovalsRequired         int          `json:"approvalsRequired"`
	AllowSelfApproval         bool         `json:"allowSelfApproval"`
	Concurrency               int          `json:"concurrency"`
}

func DefaultSettings() Settings {
	return Settings{MaxTTLHours: 720, RateLimit: 30, RateWindowSeconds: 3600, DispatchRateLimit: 300, DispatchRateWindowSeconds: 3600, BatchThreshold: 20, ApprovalsRequired: 1, Concurrency: 4, Guards: PrefixGuards{EscalatePrefixV4: 24, RejectPrefixV4: 16, EscalatePrefixV6: 64, RejectPrefixV6: 48}}
}
func settings(tx *gorm.DB) (Settings, error) {
	result := DefaultSettings()
	var row model.Setting
	err := tx.First(&row, "key = ?", "governance").Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return result, nil
	}
	if err != nil {
		return result, err
	}
	err = json.Unmarshal([]byte(row.Value), &result)
	return result, err
}
func (s *Service) Settings(ctx context.Context) (Settings, error) {
	var out Settings
	err := s.auth.WithActor(ctx, rbac.SettingsManage, false, func(tx *gorm.DB, p *rbac.Principal) error { var err error; out, err = settings(tx); return err })
	return out, err
}
func (s *Service) UpdateSettings(ctx context.Context, input Settings) error {
	if input.DispatchRateLimit < 1 || input.DispatchRateLimit > 10000 || input.DispatchRateWindowSeconds < 1 || input.DispatchRateWindowSeconds > 86400 || !input.Guards.valid() || input.MaxTTLHours < 1 || input.MaxTTLHours > 87600 || input.RateLimit < 1 || input.RateLimit > 10000 || input.RateWindowSeconds < 1 || input.RateWindowSeconds > 86400 || input.BatchThreshold < 1 || input.ApprovalsRequired < 1 || input.ApprovalsRequired > 20 || input.Concurrency < 1 || input.Concurrency > 64 {
		return auth.Invalid("Guardrail settings are outside allowed limits")
	}
	return s.auth.WithActor(ctx, rbac.SettingsManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		row := model.Setting{Key: "governance", Value: metastore.JSON(input), UpdatedBy: p.UserID, UpdatedAt: s.now()}
		if err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "key"}}, DoUpdates: clause.AssignmentColumns([]string{"value", "updated_by", "updated_at"})}).Create(&row).Error; err != nil {
			return err
		}
		return metastore.Audit(ctx, tx, p, "settings.updated", "setting", 0, "success", map[string]any{"key": "governance", "settings": input})
	})
}

type ProtectedInput struct {
	Kind   string `json:"kind"`
	Value  string `json:"value"`
	Reason string `json:"reason"`
}
type Protected struct {
	ID int64 `json:"id"`
	ProtectedInput
	CreatedAt time.Time `json:"createdAt"`
}

func normalizeProtected(in ProtectedInput) (ProtectedInput, error) {
	in.Value = strings.TrimSpace(in.Value)
	in.Reason = strings.TrimSpace(in.Reason)
	if len([]rune(in.Reason)) < 4 {
		return in, auth.Invalid("Protection reason must contain at least four characters")
	}
	switch in.Kind {
	case "ip":
		a, e := netip.ParseAddr(in.Value)
		if e != nil {
			return in, auth.Invalid("Invalid IP address")
		}
		in.Value = a.Unmap().String()
	case "cidr":
		p, e := netip.ParsePrefix(in.Value)
		if e != nil {
			return in, auth.Invalid("Invalid IP prefix")
		}
		in.Value = p.Masked().String()
	case "domain":
		d, ok := domain(in.Value)
		if !ok {
			return in, auth.Invalid("Invalid domain")
		}
		in.Value = d
	default:
		return in, auth.Invalid("Protection kind must be ip, cidr or domain")
	}
	return in, nil
}
func (s *Service) Protected(ctx context.Context) ([]Protected, error) {
	out := []Protected{}
	err := s.auth.WithActor(ctx, rbac.ProtectedManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		var rows []model.ProtectedTarget
		if e := tx.Order("id").Find(&rows).Error; e != nil {
			return e
		}
		for _, r := range rows {
			out = append(out, Protected{r.ID, ProtectedInput{r.Kind, r.Value, r.Reason}, r.CreatedAt})
		}
		return nil
	})
	return out, err
}
func (s *Service) SaveProtected(ctx context.Context, id int64, input ProtectedInput) (Protected, error) {
	input, err := normalizeProtected(input)
	if err != nil {
		return Protected{}, err
	}
	var row model.ProtectedTarget
	err = s.auth.WithActor(ctx, rbac.ProtectedManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		var err error
		row, err = s.protectedRow(tx, p, id)
		if err != nil {
			return err
		}
		row.Kind = input.Kind
		row.Value = input.Value
		row.Reason = input.Reason
		if e := tx.Save(&row).Error; e != nil {
			return auth.Conflict("Protection entry already exists or could not be saved")
		}
		return metastore.Audit(ctx, tx, p, "protected.saved", "protected_target", row.ID, "success", nil)
	})
	return Protected{row.ID, input, row.CreatedAt}, err
}
func (s *Service) DeleteProtected(ctx context.Context, id int64) error {
	return s.auth.WithActor(ctx, rbac.ProtectedManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		q := tx.Delete(&model.ProtectedTarget{}, id)
		if q.Error != nil {
			return q.Error
		}
		if q.RowsAffected == 0 {
			return auth.NotFound()
		}
		return metastore.Audit(ctx, tx, p, "protected.deleted", "protected_target", id, "success", nil)
	})
}
func (s *Service) ImportProtected(ctx context.Context, text, reason string) ([]Protected, error) {
	inputs := []ProtectedInput{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		kind := "domain"
		if _, e := netip.ParseAddr(line); e == nil {
			kind = "ip"
		} else if _, e := netip.ParsePrefix(line); e == nil {
			kind = "cidr"
		}
		in, e := normalizeProtected(ProtectedInput{kind, line, reason})
		if e != nil {
			return nil, e
		}
		inputs = append(inputs, in)
	}
	if len(inputs) == 0 || len(inputs) > 1000 {
		return nil, auth.Invalid("Import requires 1–1000 entries")
	}
	out := []Protected{}
	err := s.auth.WithActor(ctx, rbac.ProtectedManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		var err error
		out, err = s.importProtected(tx, p, inputs)
		if err != nil {
			return err
		}
		return metastore.Audit(ctx, tx, p, "protected.imported", "protected_target", 0, "success", map[string]any{"count": len(inputs)})
	})
	return out, err
}

func (s *Service) protectedRow(tx *gorm.DB, p *rbac.Principal, id int64) (model.ProtectedTarget, error) {
	row := model.ProtectedTarget{CreatedBy: p.UserID, CreatedAt: s.now()}
	if id == 0 {
		return row, nil
	}
	err := tx.First(&row, id).Error
	return row, metastore.Lookup(err)
}

func (s *Service) importProtected(tx *gorm.DB, p *rbac.Principal, inputs []ProtectedInput) ([]Protected, error) {
	out := []Protected{}
	for _, in := range inputs {
		row := model.ProtectedTarget{Kind: in.Kind, Value: in.Value, Reason: in.Reason, CreatedBy: p.UserID, CreatedAt: s.now()}
		if e := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; e != nil {
			return nil, e
		}
		out = append(out, Protected{row.ID, in, row.CreatedAt})
	}
	return out, nil
}
