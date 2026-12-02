// Package mockaudit measures registered simulator coverage using the real SFP runtime.
package mockaudit

import (
	"context"
	"sort"
	"time"

	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

type Phase struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

type Check struct {
	DeclaredIrreversible bool               `json:"declaredIrreversible,omitempty"`
	Exemption            *ExemptionDecision `json:"exemption,omitempty"`
	Note                 string             `json:"note,omitempty"`
	Kind                 string             `json:"kind"`
	ID                   string             `json:"id"`
	Status               string             `json:"status"`
	Reason               string             `json:"reason,omitempty"`
	ErrorCode            string             `json:"errorCode,omitempty"`
	Rows                 int                `json:"rows"`
	RawRows              int                `json:"rawRows"`
	MappingErrors        int                `json:"mappingErrors"`
	Requests             int                `json:"requests"`
	HTTPStatuses         []int              `json:"httpStatuses"`
	Phases               []Phase            `json:"phases,omitempty"`
	Sample               string             `json:"sample"`
	Truncated            bool               `json:"truncated"`
}

type PackageResult struct {
	Vendor     pkgspec.CatalogIdentity `json:"vendor"`
	Path       string                  `json:"path"`
	Digest     string                  `json:"digest"`
	ID         string                  `json:"id"`
	Version    string                  `json:"version"`
	Group      catalog.Group           `json:"group"`
	Mock       string                  `json:"mock"`
	Registered bool                    `json:"registered"`
	Checks     []Check                 `json:"checks"`
}

func AuditPackage(ctx context.Context, entry catalog.Entry, p *pkgspec.Package) PackageResult {
	r := PackageResult{Vendor: entry.Vendor, ID: entry.ID, Version: entry.Version, Path: entry.Path, Digest: p.Digest, Group: entry.Group, Mock: p.Catalog.Mock, Checks: inventory(p)}
	var definition mock.Definition
	for _, d := range mock.List() {
		if d.ID == r.Mock {
			definition, r.Registered = d, true
		}
	}
	for i := range r.Checks {
		check := &r.Checks[i]
		if !r.Registered {
			check.Status, check.Reason = "blocked", "no_mock"
			continue
		}
		if ctx.Err() != nil {
			check.Status, check.Reason = "blocked", "canceled"
			continue
		}
		runCheck(ctx, p, definition, check)
	}
	return r
}

func inventory(p *pkgspec.Package) []Check {
	checks := []Check{{Kind: "mock", ID: "start"}, {Kind: "probe", ID: p.Probe.Operation}}
	var datasets, capabilities []Check
	for _, d := range p.Datasets {
		datasets = append(datasets, Check{Kind: "dataset", ID: d.ID})
	}
	for _, b := range p.Bindings {
		definition, _ := p.Capability(b.Capability)
		capabilities = append(capabilities, Check{Kind: definition.Kind, ID: b.Capability, DeclaredIrreversible: len(b.Irreversible) > 0})
	}
	sort.Slice(datasets, func(i, j int) bool { return datasets[i].ID < datasets[j].ID })
	sort.Slice(capabilities, func(i, j int) bool { return capabilities[i].ID < capabilities[j].ID })
	checks = append(append(checks, datasets...), capabilities...)
	for i := range checks {
		checks[i].HTTPStatuses = []int{}
	}
	return checks
}

func runCheck(ctx context.Context, p *pkgspec.Package, definition mock.Definition, check *Check) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	c := sample(p, *check)
	check.Sample = c.Name
	s, err := start(p, definition, c, check.Kind != "mutation")
	if err != nil {
		check.Status, check.Reason = "blocked", "mock_start_failed"
		return
	}
	defer s.close()
	check.Status = "ok"
	err = s.run(ctx, check, c)
	check.Requests, check.HTTPStatuses = s.trace.snapshot()
	if err != nil {
		classify(check, err)
	}
}
