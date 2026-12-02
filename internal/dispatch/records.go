package dispatch

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/JimWen/secfabric/internal/auth"
	"slices"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

func (s *Service) ListRecords(ctx context.Context, page, pageSize int, filters ...RecordFilter) (metastore.Page[Record], error) {
	items := []Record{}
	err := s.auth.WithActor(ctx, rbac.DispatchRead, false, func(tx *gorm.DB, p *rbac.Principal) error {
		scope, err := dispatchRecordScope(tx, p.Scope)
		if err != nil {
			return err
		}
		if len(filters) > 0 {
			scope, err = filterRecords(scope, filters[0])
			if err != nil {
				return err
			}
		}
		var rows []model.DispatchRecord
		if err := scope.Order("id DESC").Find(&rows).Error; err != nil {
			return err
		}
		for _, row := range rows {
			item := recordDTO(row)
			if err := recordNames(tx, &item); err != nil {
				return err
			}
			if err := recordComment(tx, row, &item); err != nil {
				return err
			}

			items = append(items, item)
		}
		return nil
	})
	if err != nil {
		return metastore.Page[Record]{}, err
	}
	return metastore.Paginate(items, page, pageSize)
}
func dispatchRecordScope(tx *gorm.DB, scope rbac.Scope) (*gorm.DB, error) {
	base := tx.Model(&model.DispatchRecord{})
	if scope.All {
		return base, nil
	}
	var devices []model.Device
	if err := tx.Select("id", "labels").Find(&devices).Error; err != nil {
		return nil, err
	}
	ids := []int64{}
	for _, device := range devices {
		var labels map[string]string
		if err := json.Unmarshal([]byte(device.Labels), &labels); err != nil {
			return nil, err
		}
		if scope.Matches(labels) {
			ids = append(ids, device.ID)
		}
	}
	return base.Where("device_id IN ?", ids), nil
}
func recordDTO(row model.DispatchRecord) Record {
	return Record{EventStatus: row.EventStatus, FailureCode: recordFailureCode(row), FailureMessage: failureMessage(recordFailureCode(row)), EnrichmentMethod: row.EnrichmentMethod, ID: row.ID, RuleID: row.RuleID, DedupKey: row.DedupKey, DeviceID: row.DeviceID, TicketID: row.TicketID, TicketNumber: row.TicketNumber, TicketURL: row.TicketURL, ChangeID: row.ChangeID, SourceChangeID: row.SourceChangeID, Result: row.Result, EnrichmentError: row.EnrichmentError, SuppressedCount: row.SuppressedCount, CreatedAt: row.CreatedAt}
}

func filterRecords(tx *gorm.DB, f RecordFilter) (*gorm.DB, error) {
	if f.RecordID != nil {
		if *f.RecordID <= 0 {
			return nil, auth.Invalid("Record ID must be positive")
		}
		tx = tx.Where("id = ?", *f.RecordID)
	}
	if f.RuleID < 0 || f.SourceChangeID < 0 || f.ChangeID < 0 {
		return nil, auth.Invalid("Record filter IDs must be nonnegative")
	}
	if f.Result != "" && !slices.Contains([]string{"created", "commented", "suppressed", "failed", "pending", "blocked"}, f.Result) {
		return nil, auth.Invalid("Invalid dispatch record result")
	}
	var from, to time.Time
	var err error
	if f.From != "" {
		from, err = time.Parse(time.RFC3339Nano, f.From)
		if err != nil {
			return nil, auth.Invalid("From must be an RFC3339 timestamp")
		}
	}
	if f.To != "" {
		to, err = time.Parse(time.RFC3339Nano, f.To)
		if err != nil {
			return nil, auth.Invalid("To must be an RFC3339 timestamp")
		}
	}
	if !from.IsZero() && !to.IsZero() && from.After(to) {
		return nil, auth.Invalid("From must not be later than to")
	}
	for column, id := range map[string]int64{"rule_id": f.RuleID, "source_change_id": f.SourceChangeID, "change_id": f.ChangeID} {
		if id > 0 {
			tx = tx.Where(column+" = ?", id)
		}
	}
	if f.Result != "" {
		tx = tx.Where("result = ?", f.Result)
	}
	if !from.IsZero() {
		tx = tx.Where("created_at >= ?", from.UTC())
	}
	if !to.IsZero() {
		tx = tx.Where("created_at <= ?", to.UTC())
	}
	return tx, nil
}
func recordNames(tx *gorm.DB, item *Record) error {
	var rules []model.DispatchRule
	if err := tx.Select("id", "name").Where("id = ?", item.RuleID).Find(&rules).Error; err != nil {
		return err
	}
	if len(rules) > 0 {
		item.RuleName = rules[0].Name
	}
	var devices []model.Device
	if err := tx.Select("id", "name", "package_name", "package_version").Where("id = ?", item.DeviceID).Find(&devices).Error; err != nil {
		return err
	}
	if len(devices) == 0 {
		return nil
	}
	item.DeviceName = devices[0].Name
	var packages []model.PackageRecord
	if err := tx.Select("vendor").Where("name = ? AND version = ?", devices[0].PackageName, devices[0].PackageVersion).Find(&packages).Error; err != nil {
		return err
	}
	if len(packages) > 0 {
		item.DeviceVendor = packages[0].Vendor
	}
	return nil
}

// Reuse the already persisted, redacted linkage comment. Event input and the
// original ticket description are never returned by this projection.
func recordComment(tx *gorm.DB, row model.DispatchRecord, item *Record) error {
	if row.SourceChangeID == 0 || !approvalStatus(row.EventStatus) || row.EventStatus == "pending_approval" || row.ChangeID == 0 {
		return nil
	}
	var child model.Change
	err := tx.Select("input", "capability").First(&child, row.ChangeID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if child.Capability != "ticket.comment" {
		return nil
	}
	var input struct {
		Body string `json:"body"`
	}
	if err := json.Unmarshal([]byte(child.Input), &input); err != nil {
		return err
	}
	item.Comment = input.Body
	return nil
}
