package catalog

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"sigs.k8s.io/yaml"
)

// Deferred registrations deliberately cannot contain package paths, versions,
// executable support, mock definitions or installation settings.
type deferredRegistration struct {
	ID              string                  `json:"id"`
	Category        string                  `json:"category"`
	Vendor          pkgspec.CatalogIdentity `json:"vendor"`
	Product         pkgspec.CatalogIdentity `json:"product"`
	ProductVersions string                  `json:"productVersions,omitempty"`
	Sources         []string                `json:"sources"`
	Reason          pkgspec.Localized       `json:"reason"`
	SourceRefs      []string                `json:"sourceRefs"`
}

func deferredRecords(data []byte, seen map[string]bool) ([]record, error) {
	var source struct {
		Entries []deferredRegistration `json:"entries"`
	}
	if err := yaml.UnmarshalStrict(data, &source); err != nil {
		return nil, fmt.Errorf("deferred catalog: %w", err)
	}
	out := make([]record, 0, len(source.Entries))
	for _, item := range source.Entries {
		if err := item.validate(); err != nil {
			return nil, fmt.Errorf("deferred catalog %q: %w", item.ID, err)
		}
		if seen[item.ID] {
			return nil, fmt.Errorf("duplicate catalog identity %s", item.ID)
		}
		seen[item.ID] = true
		entry := Entry{ID: item.ID, Name: item.ID, Status: "deferred", Installable: false,
			DisplayName: item.Product.Title, ProductVersions: item.ProductVersions, DeferredReason: item.Reason, SourceRefs: item.SourceRefs,
			CatalogMetadata: pkgspec.CatalogMetadata{Category: item.Category, Vendor: item.Vendor, Product: item.Product, Sources: item.Sources, Verification: "none", Tags: []string{"deferred"}},
			Classification:  ClassificationSummary{Classes: map[string]int{}}, Capabilities: []string{}, Datasets: []pkgspec.DatasetSummary{}, Pagination: []string{}, InstalledVersions: []InstalledVersion{},
		}
		out = append(out, record{entry: entry})
	}
	return out, nil
}

var registrationID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

func (r deferredRegistration) validate() error {
	if !registrationID.MatchString(r.ID) || !registrationID.MatchString(r.Vendor.ID) || !registrationID.MatchString(r.Product.ID) {
		return fmt.Errorf("service, vendor and product require stable identifiers")
	}
	switch r.Category {
	case "firewall", "waf", "ids-ips", "ndr", "apt-sandbox", "hids", "edr", "vuln", "asset", "intel", "honeypot", "siem", "identity", "cloud", "gateway", "notify", "demo":
	default:
		return fmt.Errorf("unknown category %q", r.Category)
	}
	for _, text := range []pkgspec.Localized{r.Vendor.Title, r.Product.Title, r.Reason} {
		if strings.TrimSpace(text["zh"]) == "" || strings.TrimSpace(text["en"]) == "" {
			return fmt.Errorf("vendor, product and reason require zh and en text")
		}
	}
	if len(r.Sources) == 0 || len(r.SourceRefs) == 0 {
		return fmt.Errorf("sources and sourceRefs are required")
	}
	for _, source := range r.Sources {
		switch source {
		case "flocks", "octobus", "vendor-docs", "manual":
		default:
			return fmt.Errorf("unknown source %q", source)
		}
	}
	for _, value := range append(append([]string{}, r.Sources...), r.SourceRefs...) {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("source references must not be blank")
		}
	}
	return nil
}
