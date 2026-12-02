package registry

import (
	"bytes"
	"encoding/json"
	"sort"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/capability"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"gorm.io/gorm"
)

// SourcePackage identifies an active declaring package for API detail links.
type SourcePackage struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
}

// Definition associates a capability with its active declaring packages, even
// when the caller currently has no matching devices.
type Definition struct {
	capability.Definition
	SourcePackages []SourcePackage `json:"sourcePackages"`
}

// CapabilityDefinitions resolves the builtin dictionary before active package
// definitions. Imported bytes are integrity-checked before schemas become usable.
func CapabilityDefinitions(db *gorm.DB) ([]Definition, error) {
	entries := map[string]Definition{}
	for _, d := range capability.List() {
		entries[d.ID] = Definition{d, []SourcePackage{}}
	}
	var rows []model.PackageRecord
	if err := db.Where("status = ?", "active").Order("name, version").Find(&rows).Error; err != nil {
		return nil, auth.SafeError(err)
	}
	for _, row := range rows {
		p, err := Decode(row)
		if err != nil {
			return nil, err
		}
		mergeDefinitions(entries, p, SourcePackage{row.ID, row.Name, row.Version})
	}
	result := make([]Definition, 0, len(entries))
	for _, entry := range entries {
		result = append(result, entry)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}
func mergeDefinitions(entries map[string]Definition, p *pkgspec.Package, source SourcePackage) {
	for _, d := range p.Definitions {
		if _, builtin := capability.Lookup(d.ID); builtin {
			continue
		}
		d = effectiveDefinition(p, d)
		entry, exists := entries[d.ID]
		if !exists {
			entry = Definition{d, []SourcePackage{}}
		}
		if exists && d.Kind == "readonly" && entry.Kind == "readonly" && !sameSchema(entry.Input, d.Input) {
			if input, compatible := optionalInputUnion(entry.Input, d.Input); compatible {
				entry.Input = input
			}
		}
		if d.Risk > entry.Risk {
			entry.Risk = d.Risk
		}
		entry.SourcePackages = append(entry.SourcePackages, source)
		entries[d.ID] = entry
	}
}
func effectiveDefinition(p *pkgspec.Package, d capability.Definition) capability.Definition {
	if d.Kind != "mutation" || d.Risk != "L1" {
		return d
	}
	d.Risk = "L2"
	for _, b := range p.Bindings {
		if b.Capability == d.ID {
			d.Risk = b.Risk
			break
		}
	}
	return d
}
func LookupCapability(db *gorm.DB, id string) (capability.Definition, bool, error) {
	if d, ok := capability.Lookup(id); ok {
		return d, true, nil
	}
	definitions, err := CapabilityDefinitions(db)
	if err != nil {
		return capability.Definition{}, false, err
	}
	for _, d := range definitions {
		if d.ID == id {
			return d.Definition, true, nil
		}
	}
	return capability.Definition{}, false, nil
}

// Called only inside the auth metadata transaction, whose lock precedes all
// reads and serializes imports across PostgreSQL replicas (SQLite: one writer).
// Disabled versions also reserve their schemas, so re-enabling is deterministic.
func checkDefinitionConflicts(tx *gorm.DB, p *pkgspec.Package) error {
	if len(p.Definitions) == 0 && len(p.DataExtensions) == 0 {
		return nil
	}
	var rows []model.PackageRecord
	if err := tx.Order("id").Find(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		previous, err := Decode(row)
		if err != nil {
			return err
		}
		if dataExtensionsConflict(p, previous) {
			return metastore.Error(409, "SF_DATA_KIND_CONFLICT", "An imported package defines a different data field contract")
		}
		if definitionsConflict(p.Definitions, previous.Definitions) &&
			!(p.Metadata.Name == previous.Metadata.Name && optionalReadonlyDefinitions(p.Definitions, previous.Definitions)) {
			return metastore.Error(409, "SF_CAPABILITY_CONFLICT", "An imported package defines this capability with a different contract")
		}
	}
	return nil
}
func definitionsConflict(incoming, existing []capability.Definition) bool {
	byID := map[string]capability.Definition{}
	for _, d := range existing {
		byID[d.ID] = d
	}
	for _, d := range incoming {
		previous, ok := byID[d.ID]
		if ok && (d.Kind != previous.Kind || d.Risk != previous.Risk || !sameSchema(d.Input, previous.Input) || !sameSchema(d.Output, previous.Output)) {
			return true
		}
	}
	return false
}
func sameSchema(a, b map[string]any) bool {
	// Compare validation and governance contracts, excluding only presentation
	// titles at schema positions. Literal data and property names stay intact.
	left, err := json.Marshal(schemaContract(a))
	if err != nil {
		return false
	}
	right, err := json.Marshal(schemaContract(b))
	return err == nil && bytes.Equal(left, right)
}

func dataExtensionsConflict(a, b *pkgspec.Package) bool {
	existing := dataContracts(b)
	for key, value := range dataContracts(a) {
		if previous, ok := existing[key]; ok && !sameJSONContract(value, previous) {
			return true
		}
	}
	return false
}
func dataContracts(p *pkgspec.Package) map[string]any {
	out := map[string]any{}
	for _, kind := range p.DataExtensions {
		out["kind:"+kind.Key] = kind.DataTypes
		for _, field := range kind.Fields {
			out["field:"+field.Key] = field
		}
	}
	return out
}
func sameJSONContract(a, b any) bool {
	x, e := json.Marshal(a)
	y, f := json.Marshal(b)
	return e == nil && f == nil && bytes.Equal(x, y)
}
