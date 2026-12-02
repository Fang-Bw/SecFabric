package change

import (
	"context"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
	"gorm.io/gorm"
)

func (s *Service) Capabilities(ctx context.Context) ([]query.Availability, error) {
	out := []query.Availability{}
	err := s.auth.WithActor(ctx, rbac.ChangeCreate, false, func(tx *gorm.DB, p *rbac.Principal) error {
		definitions, e := registry.CapabilityDefinitions(tx)
		if e != nil {
			return e
		}
		rows, e := query.Select(tx, p.Scope, query.Selector{})
		if e != nil {
			return e
		}
		packages, e := query.Packages(tx)
		if e != nil {
			return e
		}
		var bindings []model.PackageBinding
		if e = tx.Find(&bindings).Error; e != nil {
			return e
		}
		out = mutationAvailability(definitions, rows, packages, bindings)
		return nil
	})
	return out, err
}
func (s *Service) Devices(ctx context.Context) ([]map[string]any, error) {
	out := []map[string]any{}
	err := s.auth.WithActor(ctx, rbac.ChangeCreate, false, func(tx *gorm.DB, p *rbac.Principal) error {
		var rows []model.Device
		if e := tx.Order("id").Find(&rows).Error; e != nil {
			return e
		}
		out = scopedDeviceOptions(rows, p)
		return addDeviceSupport(tx, out)
	})
	return out, err
}

func addDeviceSupport(tx *gorm.DB, devices []map[string]any) error {
	packages, err := query.Packages(tx)
	if err != nil {
		return err
	}
	for _, d := range devices {
		key := d["packageName"].(string) + "@" + d["packageVersion"].(string)
		row, ok := packages[key]
		if !ok {
			continue
		}
		pkg, err := registry.Decode(row)
		if err != nil {
			return err
		}
		d["support"] = pkg.SupportSummary()
	}
	return nil
}

func scopedDeviceOptions(rows []model.Device, p *rbac.Principal) []map[string]any {
	out := []map[string]any{}

	for _, row := range rows {
		labels := decode[map[string]string](row.Labels)
		if !p.Scope.Matches(labels) {
			continue
		}
		out = append(out, map[string]any{"id": row.ID, "name": row.Name, "labels": labels, "healthStatus": row.HealthStatus, "enabled": row.Enabled, "packageName": row.PackageName, "packageVersion": row.PackageVersion})
	}
	return out
}
func mutationAvailability(definitions []registry.Definition, rows []model.Device, packages map[string]model.PackageRecord, bindings []model.PackageBinding) []query.Availability {
	supported := map[int64]map[string]bool{}
	for _, binding := range bindings {
		if supported[binding.PackageID] == nil {
			supported[binding.PackageID] = map[string]bool{}
		}
		supported[binding.PackageID][binding.Capability] = true
	}
	out := []query.Availability{}
	for _, def := range definitions {
		if def.Kind != "mutation" {
			continue
		}
		entry := query.Available(def.Definition, rows, packages, supported)
		entry.SourcePackages = def.SourcePackages
		out = append(out, entry)
	}
	return out
}
