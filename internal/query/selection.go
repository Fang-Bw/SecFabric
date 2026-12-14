package query

import (
	"context"
	"encoding/json"
	"slices"
	"sort"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/capability"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
	"gorm.io/gorm"
)

func (s *Service) selectDevices(ctx context.Context, selector Selector) ([]model.Device, error) {
	var rows []model.Device
	err := s.auth.WithActor(ctx, rbac.QueryExecute, false, func(tx *gorm.DB, p *rbac.Principal) error {
		var e error
		rows, e = Select(tx, p.Scope, selector)
		return e
	})
	return rows, err
}

// Select is the shared selector and scope boundary for query and change services.
func Select(tx *gorm.DB, scope rbac.Scope, selector Selector) ([]model.Device, error) {
	var all []model.Device
	if err := tx.Order("id ASC").Find(&all).Error; err != nil {
		return nil, err
	}
	rows := []model.Device{}
	for _, row := range all {
		if scope.Matches(rowLabels(row)) {
			rows = append(rows, row)
		}
	}
	explicit := map[int64]bool{}
	for _, id := range selector.DeviceIDs {
		explicit[id] = false
	}
	for _, row := range rows {
		if _, ok := explicit[row.ID]; ok {
			explicit[row.ID] = true
		}
	}
	denied := 0
	for _, found := range explicit {
		if !found {
			denied++
		}
	}
	if denied > 0 {
		return nil, &auth.Error{Code: "SF_SCOPE_DENIED", Message: "Explicit device targets are unavailable in your scope", Status: 403, Details: map[string]any{"count": denied}}
	}
	packages, err := Packages(tx)
	if err != nil {
		return nil, err
	}
	selected := []model.Device{}
	for _, row := range rows {
		pkg, exists := packages[row.PackageName+"@"+row.PackageVersion]
		if !row.Enabled || !exists || !deviceType(pkg, selector.DeviceTypes) {
			continue
		}
		if device.MatchesExcludeLabels(rowLabels(row), selector.ExcludeLabels) {
			continue
		}
		byLabels := (len(selector.Labels) > 0 || len(explicit) == 0) && device.MatchesLabels(rowLabels(row), selector.Labels)
		if explicit[row.ID] || byLabels {
			selected = append(selected, row)
		}
	}
	return selected, nil
}
func (s *Service) packages(ctx context.Context) (map[string]model.PackageRecord, error) {
	return Packages(s.db.WithContext(ctx))
}
func Packages(tx *gorm.DB) (map[string]model.PackageRecord, error) {
	var rows []model.PackageRecord
	if err := tx.Where("status = ?", "active").Find(&rows).Error; err != nil {
		return nil, auth.SafeError(err)
	}
	result := map[string]model.PackageRecord{}
	for _, row := range rows {
		result[row.Name+"@"+row.Version] = row
	}
	return result, nil
}
func deviceType(pkg model.PackageRecord, wanted []string) bool {
	if len(wanted) == 0 {
		return true
	}
	var actual []string
	_ = json.Unmarshal([]byte(pkg.DeviceTypes), &actual)
	for _, kind := range wanted {
		if slices.Contains(actual, kind) {
			return true
		}
	}
	return false
}
func (s *Service) Capabilities(ctx context.Context) ([]Availability, error) {
	rows, err := s.devices.Rows(ctx, rbac.QueryExecute)
	if err != nil {
		return nil, err
	}
	packages, err := s.packages(ctx)
	if err != nil {
		return nil, err
	}
	var bindings []model.PackageBinding
	if err = s.db.WithContext(ctx).Find(&bindings).Error; err != nil {
		return nil, auth.SafeError(err)
	}
	supported := map[int64]map[string]bool{}
	for _, binding := range bindings {
		if supported[binding.PackageID] == nil {
			supported[binding.PackageID] = map[string]bool{}
		}
		supported[binding.PackageID][binding.Capability] = true
	}
	entries := []Availability{}
	definitions, err := registry.CapabilityDefinitions(s.db.WithContext(ctx))
	if err != nil {
		return nil, err
	}
	for _, definition := range definitions {
		entry := Available(definition.Definition, rows, packages, supported)
		entry.SourcePackages = definition.SourcePackages
		entries = append(entries, entry)
	}
	return entries, nil
}

// Available projects capability support for an already authorized device selection.
func Available(definition capability.Definition, rows []model.Device, packages map[string]model.PackageRecord, bindings map[int64]map[string]bool) Availability {
	result := Availability{Definition: definition, Packages: []string{}, Devices: []string{}, DeviceIDs: []int64{}}
	seen := map[string]bool{}
	for _, row := range rows {
		key := row.PackageName + "@" + row.PackageVersion
		pkg, ok := packages[key]
		if !row.Enabled || !ok || !bindings[pkg.ID][definition.ID] {
			continue
		}
		result.Devices = append(result.Devices, row.Name)
		result.DeviceIDs = append(result.DeviceIDs, row.ID)
		seen[key] = true
	}
	for key := range seen {
		result.Packages = append(result.Packages, key)
	}
	sort.Strings(result.Packages)
	sort.Strings(result.Devices)
	slices.Sort(result.DeviceIDs)
	result.DeviceCount = len(result.Devices)
	result.PackageCount = len(result.Packages)
	return result
}
