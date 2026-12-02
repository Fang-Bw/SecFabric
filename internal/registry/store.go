package registry

import (
	"context"
	"errors"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

func store(tx *gorm.DB, p *pkgspec.Package, report pkgtest.Report, actor *rbac.Principal) (model.PackageRecord, bool, error) {
	var row model.PackageRecord
	err := tx.Where("name = ? AND version = ?", p.Metadata.Name, p.Metadata.Version).First(&row).Error
	if err == nil {
		if row.Digest != p.Digest {
			return row, false, metastore.Error(409, "SF_PACKAGE_CONFLICT", "This package version already has different content. Ask the package author to publish a new package version, then install it.")
		}
		return row, true, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return row, false, err
	}
	if err := checkDefinitionConflicts(tx, p); err != nil {
		return row, false, err
	}
	m := p.Metadata
	row = model.PackageRecord{Name: m.Name, Version: m.Version, DisplayName: metastore.JSON(m.DisplayName), Vendor: m.Vendor, Product: m.Product, DeviceTypes: metastore.JSON(m.DeviceTypes), License: m.License, Redistributable: m.Redistributable, Source: metastore.JSON(m.Source), Digest: p.Digest, Status: "active", Spec: metastore.JSON(p.Files), TestReport: metastore.JSON(report)}
	row.StorageVersion = pkgspec.StorageVersion
	if actor != nil {
		row.ImportedBy = actor.UserID
	}
	if err = tx.Create(&row).Error; err != nil {
		return row, false, err
	}
	for _, op := range p.VisibleOperations() {
		entry := model.PackageOperation{PackageID: row.ID, OpID: op.ID, Kind: op.Kind, Risk: op.Risk, Title: metastore.JSON(op.Title), Tags: metastore.JSON(op.Tags)}
		if err = tx.Create(&entry).Error; err != nil {
			return row, false, err
		}
	}
	for _, binding := range p.Bindings {
		entry := model.PackageBinding{PackageID: row.ID, Capability: binding.Capability, Risk: binding.Risk, HasVerify: binding.Verify != nil, HasRollback: len(binding.Rollback) > 0}
		if err = tx.Create(&entry).Error; err != nil {
			return row, false, err
		}
	}
	return row, false, nil
}
func (s *Service) SetStatus(ctx context.Context, id int64, status string) (Summary, error) {
	if status != "active" && status != "disabled" {
		return Summary{}, auth.Invalid("Package status must be active or disabled")
	}
	var result Summary
	err := s.auth.WithActor(ctx, rbac.PackageManage, false, func(tx *gorm.DB, actor *rbac.Principal) error {
		var row model.PackageRecord
		if err := tx.First(&row, id).Error; err != nil {
			return metastore.Lookup(err)
		}
		if err := tx.Model(&row).Update("status", status).Error; err != nil {
			return err
		}
		result = summary(row)
		action := "package.enable"
		if status == "disabled" {
			action = "package.disable"
		}
		return metastore.Audit(ctx, tx, actor, action, "package", id, "success", map[string]any{"name": row.Name, "version": row.Version})
	})
	return result, err
}
func (s *Service) Delete(ctx context.Context, id int64) error {
	return s.auth.WithActor(ctx, rbac.PackageManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		var row model.PackageRecord
		if err := tx.First(&row, id).Error; err != nil {
			return metastore.Lookup(err)
		}
		var count int64
		if err := tx.Model(&model.Device{}).Where("package_name = ? AND package_version = ?", row.Name, row.Version).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return metastore.Error(409, "SF_PACKAGE_IN_USE", "Package is referenced by devices; disable it instead")
		}
		if err := tx.Delete(&row).Error; err != nil {
			return err
		}
		return metastore.Audit(ctx, tx, p, "package.delete", "package", id, "success", map[string]any{"name": row.Name, "version": row.Version, "digest": row.Digest})
	})
}
