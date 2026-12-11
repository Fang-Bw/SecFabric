// Package catalog provides the embedded, redistributable SFP catalog.
package catalog

import (
	"fmt"
	"sort"
	"sync"

	"github.com/JimWen/secfabric/internal/pkgspec"
	packagedata "github.com/JimWen/secfabric/packages"
)

type Entry struct {
	TagTitles      map[string]pkgspec.Localized `json:"tagTitles"`
	Group          Group                        `json:"group"`
	VendorRank     int                          `json:"vendorRank"`
	Status         string                       `json:"status"`
	Installable    bool                         `json:"installable"`
	DeferredReason pkgspec.Localized            `json:"deferredReason,omitempty"`
	SourceRefs     []string                     `json:"sourceRefs,omitempty"`
	Support        pkgspec.Support              `json:"support"`
	aliases        []string
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	Version        string            `json:"version"`
	DisplayName    pkgspec.Localized `json:"displayName"`
	pkgspec.CatalogMetadata
	Classification    ClassificationSummary    `json:"classification"`
	ProductVersions   string                   `json:"productVersions"`
	OperationCount    int                      `json:"operationCount"`
	CapabilityCount   int                      `json:"capabilityCount"`
	DatasetCount      int                      `json:"datasetCount"`
	Capabilities      []string                 `json:"capabilities"`
	Datasets          []pkgspec.DatasetSummary `json:"datasets"`
	AuthType          string                   `json:"authType"`
	Pagination        []string                 `json:"pagination"`
	Path              string                   `json:"path"`
	Readme            string                   `json:"readme,omitempty"`
	InstalledVersions []InstalledVersion       `json:"installedVersions"`
	Installed         bool                     `json:"installed"`
	CanUpgrade        bool                     `json:"canUpgrade"`
}

// ClassificationSummary omits operation identifiers from public APIs.
type ClassificationSummary struct {
	TotalReadonly     int            `json:"totalReadonly"`
	Classified        int            `json:"classified"`
	Confirmed         int            `json:"confirmed"`
	Suggested         int            `json:"suggested"`
	Coverage          float64        `json:"coverage"`
	ConfirmedCoverage float64        `json:"confirmedCoverage"`
	Classes           map[string]int `json:"classes"`
}

func classificationSummary(p *pkgspec.Package) ClassificationSummary {
	report := pkgspec.Classify(p)
	return ClassificationSummary{report.TotalReadonly, report.Classified, report.Confirmed, report.Suggested, report.Coverage, report.ConfirmedCoverage, report.Classes}
}

type InstalledVersion struct {
	Name    string `json:"name"`
	ID      int64  `json:"id"`
	Version string `json:"version"`
	Status  string `json:"status"`
}
type record struct {
	entry Entry
	spec  *pkgspec.Package
}

var embedded = sync.OnceValues(load)

func load() ([]record, error) {
	tags, err := ParseTagRegistry(packagedata.TagSource())
	if err != nil {
		return nil, err
	}
	vendors, err := ParseVendorRegistry(packagedata.VendorSource())
	if err != nil {
		return nil, err
	}
	roots, err := packagedata.Roots()
	if err != nil {
		return nil, err
	}
	out := make([]record, 0, len(roots))
	seen := map[string]bool{}
	for _, root := range roots {
		files, err := packagedata.Files(root)
		if err != nil {
			return nil, err
		}
		p, r := pkgspec.FromFiles(files)
		if len(r.Errors) > 0 {
			return nil, fmt.Errorf("catalog %s: %s", root, r.String())
		}
		if err := pkgspec.RequireCompleteClassification(p); err != nil {
			return nil, fmt.Errorf("catalog %s: %w", root, err)
		}
		if p.Catalog == nil || !p.Metadata.Redistributable {
			return nil, fmt.Errorf("catalog %s requires metadata and redistribution permission", root)
		}
		if seen[p.Metadata.Name] {
			return nil, fmt.Errorf("duplicate catalog identity %s", p.Metadata.Name)
		}
		seen[p.Metadata.Name] = true
		e := Entry{Status: "available", Installable: true, Support: p.SupportSummary(), Classification: classificationSummary(p), ID: p.Metadata.Name, Name: p.Metadata.Name, Version: p.Metadata.Version, DisplayName: p.Metadata.DisplayName, ProductVersions: p.Metadata.ProductVersions, CatalogMetadata: *p.Catalog, OperationCount: len(p.Operations), CapabilityCount: len(p.Bindings), DatasetCount: len(p.Datasets), Capabilities: []string{}, Datasets: p.DatasetSummaries(), AuthType: p.Connector.AuthLabel(), Pagination: []string{}, Path: root, Readme: string(p.Files["README.md"]), InstalledVersions: []InstalledVersion{}}
		vendor, group, err := vendors.Resolve(e.Vendor)
		if err != nil {
			return nil, fmt.Errorf("catalog %s: %w", root, err)
		}
		e.Group, e.VendorRank = group, vendor.Rank
		e.TagTitles, err = tags.Resolve(e.Tags)
		if err != nil {
			return nil, fmt.Errorf("catalog %s: %w", root, err)
		}
		e.aliases = predecessorNames[p.Metadata.Name]
		for _, b := range p.Bindings {
			e.Capabilities = append(e.Capabilities, b.Capability)
		}
		sort.Strings(e.Capabilities)
		pages := map[string]bool{}
		for _, o := range p.Operations {
			if o.Pagination != nil {
				pages[o.Pagination.Type] = true
			}
		}
		for page := range pages {
			e.Pagination = append(e.Pagination, page)
		}
		sort.Strings(e.Pagination)
		out = append(out, record{e, p})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].entry, out[j].entry
		if a.Group.Order != b.Group.Order {
			return a.Group.Order < b.Group.Order
		}
		if a.VendorRank != b.VendorRank {
			return a.VendorRank < b.VendorRank
		}
		if a.Vendor.ID != b.Vendor.ID {
			return a.Vendor.ID < b.Vendor.ID
		}
		if out[i].entry.Category != out[j].entry.Category {
			return out[i].entry.Category < out[j].entry.Category
		}
		return out[i].entry.ID < out[j].entry.ID
	})
	return out, nil
}

// Entries returns a fresh catalog snapshot suitable for deterministic generation.
func Entries() ([]Entry, error) {
	rows, err := embedded()
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(rows))
	for _, r := range rows {
		entries = append(entries, r.entry)
	}
	return entries, nil
}
