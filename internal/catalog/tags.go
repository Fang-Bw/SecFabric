package catalog

import (
	"fmt"
	"maps"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"sigs.k8s.io/yaml"
)

// TagRegistry controls repository publication, not external or historical imports.
type TagRegistry struct {
	titles map[string]pkgspec.Localized
}

func ParseTagRegistry(data []byte) (*TagRegistry, error) {
	var source struct {
		Tags []pkgspec.CatalogIdentity `json:"tags"`
	}
	if err := yaml.UnmarshalStrict(data, &source); err != nil {
		return nil, fmt.Errorf("tag registry: %w", err)
	}
	if len(source.Tags) == 0 {
		return nil, fmt.Errorf("tag registry requires tags")
	}
	r := &TagRegistry{titles: map[string]pkgspec.Localized{}}
	for _, tag := range source.Tags {
		if !registryID.MatchString(tag.ID) || !localizedTitle(tag.Title) || r.titles[tag.ID] != nil {
			return nil, fmt.Errorf("invalid or duplicate catalog tag %q", tag.ID)
		}
		r.titles[tag.ID] = tag.Title
	}
	return r, nil
}

// Resolve returns only the requested tags, using canonical localized titles.
func (r *TagRegistry) Resolve(tags []string) (map[string]pkgspec.Localized, error) {
	titles := map[string]pkgspec.Localized{}
	for _, id := range tags {
		title, ok := r.titles[id]
		if !ok {
			return nil, fmt.Errorf("unregistered catalog tag %q", id)
		}
		if titles[id] != nil {
			return nil, fmt.Errorf("duplicate catalog tag %q", id)
		}
		titles[id] = maps.Clone(title)
	}
	return titles, nil
}
