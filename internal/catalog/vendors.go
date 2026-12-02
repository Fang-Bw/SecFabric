package catalog

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"sigs.k8s.io/yaml"
)

// Group describes the shared ordering used by the API, console and inventories.
type Group struct {
	ID    string            `json:"id"`
	Title pkgspec.Localized `json:"title"`
	Order int               `json:"order"`
}
type Vendor struct {
	ID           string            `json:"id"`
	Title        pkgspec.Localized `json:"title"`
	Group        string            `json:"group"`
	Rank         int               `json:"rank"`
	SourceRefs   []string          `json:"sourceRefs"`
	IdentityNote string            `json:"identityNote,omitempty"`
}
type VendorRegistry struct {
	Groups  []Group  `json:"groups"`
	Vendors []Vendor `json:"vendors"`
}

var registryID = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// ParseVendorRegistry validates publishing metadata, not imported package data.
// Historical and external packages remain readable without registry membership.
func ParseVendorRegistry(data []byte) (*VendorRegistry, error) {
	var r VendorRegistry
	if err := yaml.UnmarshalStrict(data, &r); err != nil {
		return nil, fmt.Errorf("vendor registry: %w", err)
	}
	if len(r.Groups) == 0 || len(r.Vendors) == 0 {
		return nil, fmt.Errorf("vendor registry requires groups and vendors")
	}
	groups, orders := map[string]bool{}, map[int]bool{}
	for _, g := range r.Groups {
		if !registryID.MatchString(g.ID) || !localizedTitle(g.Title) || g.Order <= 0 || groups[g.ID] || orders[g.Order] {
			return nil, fmt.Errorf("invalid or duplicate catalog group %q", g.ID)
		}
		groups[g.ID], orders[g.Order] = true, true
	}
	ids := map[string]bool{}
	for _, v := range r.Vendors {
		if !registryID.MatchString(v.ID) || !localizedTitle(v.Title) || !groups[v.Group] || v.Rank <= 0 || ids[v.ID] || len(v.SourceRefs) == 0 {
			return nil, fmt.Errorf("invalid or duplicate catalog vendor %q", v.ID)
		}
		ids[v.ID] = true
	}
	return &r, nil
}
func localizedTitle(title pkgspec.Localized) bool {
	return strings.TrimSpace(title["zh"]) != "" && strings.TrimSpace(title["en"]) != ""
}
func (r *VendorRegistry) Resolve(identity pkgspec.CatalogIdentity) (Vendor, Group, error) {
	for _, vendor := range r.Vendors {
		if vendor.ID != identity.ID {
			continue
		}
		if !reflect.DeepEqual(vendor.Title, identity.Title) {
			return Vendor{}, Group{}, fmt.Errorf("catalog vendor %q title differs from registry", identity.ID)
		}
		for _, group := range r.Groups {
			if group.ID == vendor.Group {
				return vendor, group, nil
			}
		}
	}
	return Vendor{}, Group{}, fmt.Errorf("unregistered catalog vendor %q", identity.ID)
}
