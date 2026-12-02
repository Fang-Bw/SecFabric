package mockaudit

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestCatalogReportMatchesReexecution(t *testing.T) {
	r, err := RunRegistered(context.Background(), "../..")
	require.NoError(t, err)
	entries, err := catalog.Entries()
	require.NoError(t, err)
	require.Len(t, r.Packages, len(entries))
	for i, e := range entries {
		require.Equal(t, e.ID, r.Packages[i].ID, "retain catalog group/vendor/category order")
		require.Len(t, r.Packages[i].Checks, 2+e.DatasetCount+e.CapabilityCount)
	}
	files, err := r.Files()
	require.NoError(t, err)
	for name, data := range files {
		committed, err := os.ReadFile("../../docs/catalog/" + name)
		require.NoError(t, err, "run make mock-audit")
		require.True(t, bytes.Equal(committed, data), "%s drift; run make mock-audit", name)
	}
}

func TestReportRendersEveryGapWithAdviceAndEscapesTableCells(t *testing.T) {
	r := Report{Packages: []PackageResult{{ID: "fixture-package", Group: catalog.Group{ID: "fixture", Title: pkgspec.Localized{"zh": "测试", "en": "Fixture"}}, Checks: []Check{{Kind: "dataset", ID: "pipe|line\nnext", Status: "gap", Reason: "mapping_error", MappingErrors: 2}}}}}
	files, err := r.Files()
	require.NoError(t, err)
	require.True(t, json.Valid(files["mock-coverage.json"]))
	md := string(files["mock-coverage.md"])
	require.Contains(t, md, "测试 / Fixture")
	require.Contains(t, md, "pipe\\|line next")
	require.Contains(t, md, "mapping_error")
	require.Contains(t, md, "人日")
	require.Equal(t, 1, r.Summary().Gaps)
	require.Equal(t, 1, r.Summary().Reasons["mapping_error"])
}

func TestCanceledAuditDoesNotPublishPartialCoverage(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Run(ctx)
	require.ErrorIs(t, err, context.Canceled)
}

func TestReportSummarizesGroupsAndVendorsWithoutCountingExemptionsAsPasses(t *testing.T) {
	g := catalog.Group{ID: "security", Title: pkgspec.Localized{"zh": "安全厂商"}}
	v := pkgspec.CatalogIdentity{ID: "fixture-vendor", Title: pkgspec.Localized{"zh": "合成厂商"}}
	r := Report{Packages: []PackageResult{
		{ID: "first", Group: g, Vendor: v, Checks: []Check{{Status: "ok"}, {Status: "not_applicable", Exemption: &ExemptionDecision{Category: "initial_state", ObservedStatus: "gap"}}}},
		{ID: "second", Group: g, Vendor: v, Checks: []Check{{Status: "gap", Reason: "mapping_error"}}},
	}}
	files, err := r.Files()
	require.NoError(t, err)
	md := string(files["mock-coverage.md"])
	require.Contains(t, md, "| 安全厂商 | 2 | 3 | 1 | 1 | 1 |")
	require.Contains(t, md, "| 安全厂商 / 合成厂商 (`fixture-vendor`) | 2 | 3 | 1 | 1 | 1 |")
}
