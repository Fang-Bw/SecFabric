package dataquery

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

type SavedQuery struct {
	ID        int64   `json:"id"`
	OwnerID   int64   `json:"ownerId"`
	Name      string  `json:"name"`
	Shared    bool    `json:"shared"`
	Spec      Request `json:"spec"`
	CreatedAt string  `json:"createdAt"`
	UpdatedAt string  `json:"updatedAt"`
}
type HistoryEntry struct {
	ID        int64   `json:"id"`
	Spec      Request `json:"spec"`
	CreatedAt string  `json:"createdAt"`
}

func (s *Service) recordSearch(ctx context.Context, r Request, out Response, devices int) error {
	return s.auth.WithActor(ctx, rbac.DataSearch, false, func(tx *gorm.DB, p *rbac.Principal) error {
		h := model.QueryHistory{OwnerID: p.UserID, Spec: metastore.JSON(r), CreatedAt: s.options.Now().UTC()}
		if err := tx.Create(&h).Error; err != nil {
			return err
		}
		var ids []int64
		if err := tx.Model(&model.QueryHistory{}).Where("owner_id = ?", p.UserID).Order("id DESC").Offset(50).Pluck("id", &ids).Error; err != nil {
			return err
		}
		if len(ids) > 0 {
			if err := tx.Where("id IN ?", ids).Delete(&model.QueryHistory{}).Error; err != nil {
				return err
			}
		}
		return metastore.Audit(ctx, tx, p, "data.search", "data", 0, "success", map[string]any{"kind": r.Kind, "dataTypes": r.DataTypes, "conditions": filter.Summary(r.Filter), "devices": devices, "fetched": out.Basis.Fetched, "matched": out.Basis.Matched, "truncated": out.Basis.Truncated, "latencyMs": out.LatencyMs})
	})
}
func (s *Service) Save(ctx context.Context, id int64, name string, shared bool, r Request) (SavedQuery, error) {
	if strings.TrimSpace(name) == "" || len(name) > 200 {
		return SavedQuery{}, auth.Invalid("Query name must contain 1–200 bytes")
	}
	if _, _, _, err := s.prepare(ctx, &r); err != nil {
		return SavedQuery{}, err
	}
	var row model.SavedQuery
	err := s.auth.WithActor(ctx, rbac.DataSearch, false, func(tx *gorm.DB, p *rbac.Principal) error {
		now := s.options.Now().UTC()
		if id > 0 {
			if err := tx.Where("id = ? AND owner_id = ?", id, p.UserID).First(&row).Error; err != nil {
				return metastore.Lookup(err)
			}
		} else {
			row.OwnerID = p.UserID
			row.CreatedAt = now
		}
		row.Name, row.Shared, row.Spec, row.UpdatedAt = name, shared, metastore.JSON(r), now
		return tx.Save(&row).Error
	})
	return savedDTO(row), err
}
func savedDTO(r model.SavedQuery) SavedQuery {
	v := SavedQuery{ID: r.ID, OwnerID: r.OwnerID, Name: r.Name, Shared: r.Shared, CreatedAt: r.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00"), UpdatedAt: r.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z07:00")}
	_ = json.Unmarshal([]byte(r.Spec), &v.Spec)
	return v
}
func (s *Service) Saved(ctx context.Context) ([]SavedQuery, error) {
	p, err := metastore.Require(ctx, rbac.DataSearch)
	if err != nil {
		return nil, err
	}
	var rows []model.SavedQuery
	if err = s.db.WithContext(ctx).Where("owner_id = ? OR shared = ?", p.UserID, true).Order("id DESC").Find(&rows).Error; err != nil {
		return nil, auth.SafeError(err)
	}
	out := []SavedQuery{}
	for _, row := range rows {
		out = append(out, savedDTO(row))
	}
	return out, nil
}
func (s *Service) DeleteSaved(ctx context.Context, id int64) error {
	return s.auth.WithActor(ctx, rbac.DataSearch, false, func(tx *gorm.DB, p *rbac.Principal) error {
		res := tx.Where("id = ? AND owner_id = ?", id, p.UserID).Delete(&model.SavedQuery{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return auth.NotFound()
		}
		return nil
	})
}
func (s *Service) History(ctx context.Context) ([]HistoryEntry, error) {
	p, err := metastore.Require(ctx, rbac.DataSearch)
	if err != nil {
		return nil, err
	}
	var rows []model.QueryHistory
	if err = s.db.WithContext(ctx).Where("owner_id = ?", p.UserID).Order("id DESC").Limit(50).Find(&rows).Error; err != nil {
		return nil, auth.SafeError(err)
	}
	out := []HistoryEntry{}
	for _, row := range rows {
		v := HistoryEntry{ID: row.ID, CreatedAt: row.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00")}
		if err = json.Unmarshal([]byte(row.Spec), &v.Spec); err != nil {
			return nil, auth.SafeError(err)
		}
		out = append(out, v)
	}
	return out, nil
}
