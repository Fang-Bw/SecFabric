package device

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
	"gorm.io/gorm"
)

func (s *Service) Create(ctx context.Context, input WriteInput) (Device, error) {
	var result Device
	err := s.auth.WithActor(ctx, rbac.DeviceWrite, false, func(tx *gorm.DB, p *rbac.Principal) error {
		var err error
		result, err = s.create(ctx, tx, p, input)
		return err
	})
	return result, err
}
func (s *Service) create(ctx context.Context, tx *gorm.DB, p *rbac.Principal, input WriteInput) (Device, error) {
	if err := validateInput(input); err != nil {
		return Device{}, err
	}
	if p != nil && !p.Scope.Matches(input.Labels) {
		return Device{}, metastore.Error(403, "SF_SCOPE_DENIED", "Device labels are outside your scope")
	}
	if err := uniqueName(tx, input.Name, 0); err != nil {
		return Device{}, err
	}
	_, pkg, err := registry.Active(tx, input.PackageName, input.PackageVersion)
	if err != nil {
		return Device{}, err
	}
	config, secrets, err := s.prepare(pkg.Connector.Credentials, input.Config, input.Secrets, nil)
	if err != nil {
		return Device{}, err
	}
	if err = s.validateEgress(ctx, pkg, config, secrets); err != nil {
		return Device{}, err
	}
	row := model.Device{Name: input.Name, PackageName: input.PackageName, PackageVersion: input.PackageVersion, Labels: metastore.JSON(nonNilLabels(input.Labels)), Config: metastore.JSON(config), SecretCipher: []byte{0}, SecretKeyID: s.keys.ID(), Enabled: true}
	if p != nil {
		row.CreatedBy = p.UserID
	}
	if err = tx.Create(&row).Error; err != nil {
		return Device{}, err
	}
	if input.Enabled != nil {
		row.Enabled = *input.Enabled
	}
	if err = s.saveCredentials(tx, &row, secrets); err != nil {
		return Device{}, err
	}
	if err = metastore.Audit(ctx, tx, p, "device.create", "device", row.ID, "success", map[string]any{"fields": changedFields(input)}); err != nil {
		return Device{}, err
	}
	return s.public(row)
}
func validateInput(input WriteInput) error {
	if strings.TrimSpace(input.Name) == "" || len(input.Name) > 128 {
		return auth.Invalid("Device name must contain 1–128 bytes")
	}
	return validateLabels(input.Labels)
}
func uniqueName(tx *gorm.DB, name string, id int64) error {
	var count int64
	if err := tx.Model(&model.Device{}).Where("name = ? AND id <> ?", name, id).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return metastore.Error(409, "SF_DEVICE_CONFLICT", "Device name already exists")
	}
	return nil
}
func nonNilLabels(values map[string]string) map[string]string {
	if values == nil {
		return map[string]string{}
	}
	return values
}
func (s *Service) saveCredentials(tx *gorm.DB, row *model.Device, secrets map[string]any) error {
	cipher, err := s.keys.Seal([]byte(metastore.JSON(secrets)), "device:"+strconv.FormatInt(row.ID, 10))
	if err != nil {
		return err
	}
	row.SecretCipher = cipher
	row.SecretKeyID = s.keys.ID()
	row.UpdatedAt = time.Now().UTC()
	return tx.Model(row).Select("name", "package_name", "package_version", "labels", "config", "secret_cipher", "secret_key_id", "enabled", "updated_at").Updates(row).Error
}
func (s *Service) Update(ctx context.Context, id int64, input WriteInput) (Device, error) {
	var result Device
	err := s.auth.WithActor(ctx, rbac.DeviceWrite, false, func(tx *gorm.DB, p *rbac.Principal) error {
		row, err := s.scoped(tx, p, id)
		if err != nil {
			return err
		}
		if input.PackageName != "" || input.PackageVersion != "" {
			return auth.Invalid("Use the package switch preview to change package versions")
		}
		if err = s.update(ctx, tx, p, &row, input); err != nil {
			return err
		}
		result, err = s.public(row)
		return err
	})
	if err == nil {
		s.executor.Forget(strconv.FormatInt(id, 10))
	}
	return result, err
}
func (s *Service) update(ctx context.Context, tx *gorm.DB, p *rbac.Principal, row *model.Device, input WriteInput) error {
	if input.Name != "" {
		row.Name = input.Name
	}
	if err := validateInput(WriteInput{Name: row.Name, Labels: input.Labels}); err != nil {
		return err
	}
	if err := uniqueName(tx, row.Name, row.ID); err != nil {
		return err
	}
	if input.Labels != nil {
		if p != nil && !p.Scope.Matches(input.Labels) {
			return metastore.Error(403, "SF_SCOPE_DENIED", "Device labels are outside your scope")
		}
		row.Labels = metastore.JSON(input.Labels)
	}
	if input.Enabled != nil {
		row.Enabled = *input.Enabled
	}
	_, pkg, err := registry.Active(tx, row.PackageName, row.PackageVersion)
	if err != nil {
		return err
	}
	previous, err := s.open(*row)
	if err != nil {
		return err
	}
	config := input.Config
	if config == nil {
		config = map[string]any{}
		if err = json.Unmarshal([]byte(row.Config), &config); err != nil {
			return err
		}
	}
	config, secrets, err := s.prepare(pkg.Connector.Credentials, config, input.Secrets, previous)
	if err != nil {
		return err
	}
	if err = s.validateEgress(ctx, pkg, config, secrets); err != nil {
		return err
	}
	row.Config = metastore.JSON(config)
	if err = s.saveCredentials(tx, row, secrets); err != nil {
		return err
	}
	return metastore.Audit(ctx, tx, p, "device.update", "device", row.ID, "success", map[string]any{"fields": changedFields(input)})
}
func changedFields(input WriteInput) []string {
	fields := []string{}
	if input.Name != "" {
		fields = append(fields, "name")
	}
	if input.Labels != nil {
		fields = append(fields, "labels")
	}
	if input.Config != nil {
		fields = append(fields, "config")
	}
	if input.Secrets != nil {
		fields = append(fields, "secrets")
	}
	if input.Enabled != nil {
		fields = append(fields, "enabled")
	}
	if input.PackageName != "" {
		fields = append(fields, "package")
	}
	return fields
}
func (s *Service) Delete(ctx context.Context, id int64) error {
	err := s.auth.WithActor(ctx, rbac.DeviceWrite, false, func(tx *gorm.DB, p *rbac.Principal) error {
		row, err := s.scoped(tx, p, id)
		if err != nil {
			return err
		}
		if err = tx.Delete(&row).Error; err != nil {
			return err
		}
		return metastore.Audit(ctx, tx, p, "device.delete", "device", id, "success", map[string]any{})
	})
	if err == nil {
		s.executor.Forget(strconv.FormatInt(id, 10))
	}
	return err
}
