package mockaudit

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/pkgspec"
	packagedata "github.com/JimWen/secfabric/packages"
)

type Report struct {
	ExemptionsDigest string          `json:"exemptionsDigest,omitempty"`
	SchemaVersion    int             `json:"schemaVersion"`
	Seed             int64           `json:"seed"`
	Clock            string          `json:"clock"`
	RowLimit         int             `json:"rowLimit"`
	Packages         []PackageResult `json:"packages"`
}
type Summary struct {
	NotApplicable    int            `json:"notApplicable"`
	ExemptReasons    map[string]int `json:"exemptReasons"`
	Packages         int            `json:"packages"`
	AffectedPackages int            `json:"affectedPackages"`
	Checks           int            `json:"checks"`
	OK               int            `json:"ok"`
	Gaps             int            `json:"gaps"`
	Reasons          map[string]int `json:"reasons"`
}

func Run(ctx context.Context) (Report, error) {
	r := Report{SchemaVersion: 2, Seed: 42, Clock: auditTime.Format("2006-01-02T15:04:05Z"), RowLimit: 5000, Packages: []PackageResult{}}
	entries, err := catalog.Entries()
	if err != nil {
		return r, err
	}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return r, err
		}
		if !entry.Installable {
			continue
		}
		files, err := packagedata.Files(entry.Path)
		if err != nil {
			return r, err
		}
		p, validation := pkgspec.FromFiles(files)
		if len(validation.Errors) > 0 {
			return r, fmt.Errorf("invalid catalog package %s", entry.ID)
		}
		r.Packages = append(r.Packages, AuditPackage(ctx, entry, p))
	}
	return r, ctx.Err()
}
func (r Report) Files() (map[string][]byte, error) {
	encoded, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return nil, err
	}
	return map[string][]byte{"mock-coverage.json": append(encoded, '\n'), "mock-coverage.md": r.markdown()}, nil
}
func (r Report) Summary() Summary {
	s := Summary{Packages: len(r.Packages), Reasons: map[string]int{}, ExemptReasons: map[string]int{}}
	for _, p := range r.Packages {
		affected := false
		for _, c := range p.Checks {
			s.Checks++
			if c.Status == "ok" {
				s.OK++
				continue
			}
			if c.Status == "not_applicable" {
				s.NotApplicable++
				s.ExemptReasons[c.Reason]++
				continue
			}
			s.Gaps++
			s.Reasons[c.Reason]++
			affected = true
		}
		if affected {
			s.AffectedPackages++
		}
	}
	return s
}
