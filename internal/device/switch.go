package device

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
	"gorm.io/gorm"
)

type SwitchInput struct {
	PackageName    string `json:"packageName"`
	PackageVersion string `json:"packageVersion"`
	DryRun         bool   `json:"dryRun"`
}
type Diff struct {
	Added   []string `json:"added"`
	Removed []string `json:"removed"`
	Changed []string `json:"changed"`
}
type SwitchResult struct {
	DryRun       bool    `json:"dryRun"`
	Operations   Diff    `json:"operations"`
	Capabilities Diff    `json:"capabilities"`
	Device       *Device `json:"device,omitempty"`
}

func (s *Service) Switch(ctx context.Context, id int64, input SwitchInput) (SwitchResult, error) {
	result := SwitchResult{DryRun: input.DryRun}
	err := s.auth.WithActor(ctx, rbac.DeviceWrite, false, func(tx *gorm.DB, p *rbac.Principal) error {
		row, err := s.scoped(tx, p, id)
		if err != nil {
			return err
		}
		before, err := storedPackage(tx, row)
		if err != nil {
			return err
		}
		_, after, err := registry.Active(tx, input.PackageName, input.PackageVersion)
		if err != nil {
			return err
		}
		result.Operations = difference(operations(before), operations(after))
		result.Capabilities = difference(bindings(before), bindings(after))
		return s.switchVersion(ctx, tx, p, &row, after, input, &result)
	})
	if err == nil && !input.DryRun {
		s.executor.Forget(strconv.FormatInt(id, 10))
	}
	return result, err
}
func storedPackage(tx *gorm.DB, row model.Device) (*pkgspec.Package, error) {
	var pkg model.PackageRecord
	if err := tx.Where("name = ? AND version = ?", row.PackageName, row.PackageVersion).First(&pkg).Error; err != nil {
		return nil, metastore.Lookup(err)
	}
	return registry.Decode(pkg)
}
func (s *Service) switchVersion(ctx context.Context, tx *gorm.DB, p *rbac.Principal, row *model.Device, pkg *pkgspec.Package, input SwitchInput, result *SwitchResult) error {
	secrets, err := s.open(*row)
	if err != nil {
		return err
	}
	config := map[string]any{}
	if err = json.Unmarshal([]byte(row.Config), &config); err != nil {
		return err
	}
	config, secrets, err = s.prepare(pkg.Connector.Credentials, config, secrets, nil)
	if err != nil {
		return err
	}
	if err = s.validateEgress(ctx, pkg, config, secrets); err != nil {
		return err
	}
	if input.DryRun {
		return nil
	}
	row.PackageName = input.PackageName
	row.PackageVersion = input.PackageVersion
	row.Config = metastore.JSON(config)
	if err = s.saveCredentials(tx, row, secrets); err != nil {
		return err
	}
	public, err := s.public(*row)
	if err != nil {
		return err
	}
	result.Device = &public
	return metastore.Audit(ctx, tx, p, "device.package", "device", row.ID, "success", map[string]any{"packageName": input.PackageName, "packageVersion": input.PackageVersion})
}
func operations(p *pkgspec.Package) map[string]string {
	out := map[string]string{}
	for _, op := range p.VisibleOperations() {
		out[op.ID] = metastore.JSON(op)
	}
	return out
}
func bindings(p *pkgspec.Package) map[string]string {
	out := map[string]string{}
	for _, b := range p.Bindings {
		out[b.Capability] = metastore.JSON(b)
	}
	return out
}
func difference(before, after map[string]string) Diff {
	out := Diff{Added: []string{}, Removed: []string{}, Changed: []string{}}
	for id, value := range after {
		previous, ok := before[id]
		if !ok {
			out.Added = append(out.Added, id)
		} else if previous != value {
			out.Changed = append(out.Changed, id)
		}
	}
	for id := range before {
		if _, ok := after[id]; !ok {
			out.Removed = append(out.Removed, id)
		}
	}
	sort.Strings(out.Added)
	sort.Strings(out.Removed)
	sort.Strings(out.Changed)
	return out
}
