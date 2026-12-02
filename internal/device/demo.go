package device

import (
	"context"
	"errors"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"gorm.io/gorm"
)

// InitializeDemo is a trusted local bootstrap operation. It refuses to overwrite
// an existing device unless that device was explicitly marked as demonstration data.
func (s *Service) InitializeDemo(ctx context.Context, input WriteInput) error {
	return s.auth.Transaction(ctx, func(tx *gorm.DB) error {
		row, err := findDemoDevice(tx, input)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			_, err = s.create(ctx, tx, nil, input)
			return err
		}
		if err != nil {
			return err
		}
		if labels(row)["secfabric.demo"] != "true" {
			return metastore.Error(409, "SF_DEVICE_CONFLICT", "Demo device name is already in use by another device")
		}
		row.PackageName = input.PackageName
		row.PackageVersion = input.PackageVersion
		return s.update(ctx, tx, nil, &row, input)
	})
}

// Vendor walkthroughs have one device per technical package. Display metadata
// can change between releases, so an explicitly marked demo retains its ID.
func findDemoDevice(tx *gorm.DB, input WriteInput) (model.Device, error) {
	var row model.Device
	if input.Labels["secfabric.demo"] == "true" && input.Labels["secfabric.demo.key"] != "" {
		return findBuiltinDemo(tx, input)
	}
	if input.Labels["secfabric.demo"] != "true" || input.Labels["site"] != "vendor-demo" && input.Labels["vendor"] == "" {
		err := tx.Where("name = ?", input.Name).First(&row).Error
		return row, err
	}
	var candidates []model.Device
	if err := tx.Where("package_name = ? OR name = ?", input.PackageName, input.Name).Find(&candidates).Error; err != nil {
		return row, err
	}
	for _, candidate := range candidates {
		marked := labels(candidate)
		matching := candidate.PackageName == input.PackageName && marked["secfabric.demo"] == "true" && marked["site"] == input.Labels["site"] && marked["vendor"] == input.Labels["vendor"]
		if candidate.Name == input.Name && !matching {
			return row, metastore.Error(409, "SF_DEVICE_CONFLICT", "Demo device name is already in use by another device")
		}
		if !matching {
			continue
		}
		if row.ID != 0 {
			return model.Device{}, metastore.Error(409, "SF_DEVICE_CONFLICT", "Multiple vendor demo devices use this package")
		}
		row = candidate
	}
	if row.ID == 0 {
		return row, gorm.ErrRecordNotFound
	}
	return row, nil
}

// Stable demo keys allow display-name changes without creating duplicates.
// Legacy names are adopted only when the existing row is explicitly a demo.
func findBuiltinDemo(tx *gorm.DB, input WriteInput) (model.Device, error) {
	var rows []model.Device
	err := tx.Where("name IN ?", []string{input.Name, input.Labels["secfabric.demo.key"]}).Find(&rows).Error
	if err != nil {
		return model.Device{}, err
	}
	if len(rows) == 0 {
		return model.Device{}, gorm.ErrRecordNotFound
	}
	if len(rows) != 1 || labels(rows[0])["secfabric.demo"] != "true" || rows[0].PackageName != input.PackageName {
		return model.Device{}, metastore.Error(409, "SF_DEVICE_CONFLICT", "Demo device identity is already in use by another device")
	}
	return rows[0], nil
}
