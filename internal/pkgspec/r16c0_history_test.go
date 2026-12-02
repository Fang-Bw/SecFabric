package pkgspec

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/testutil/packagehistory"
	"github.com/stretchr/testify/require"
)

// Count floors alone would accept replacing an old member with an unrelated
// one. Compare every historical member (including repeated case names), while
// allowing additional operations, datasets, bindings, interfaces and cases.
func TestR16c0CatalogHistory(t *testing.T) {
	for _, path := range packagehistory.Roots(t) {
		t.Run(path, func(t *testing.T) {
			before := historicalPackage(t, path)
			current, report := Load(filepath.Join(packagehistory.Root(t), "packages", path))
			require.Empty(t, report.Errors, report.String())
			require.Equal(t, before.Metadata.Name, current.Metadata.Name)
			packagehistory.RequireCurrent(t, current.Metadata.Name, current.Metadata.Version, current.Digest, before.Metadata.Version)
			assertHistoricalMembers(t, "operations", operationIDs(before), operationIDs(current))
			assertHistoricalMembers(t, "datasets", datasetIDs(before), datasetIDs(current))
			assertHistoricalMembers(t, "bindings", bindingIDs(before), bindingIDs(current))
			assertHistoricalMembers(t, "cases", caseIDs(before), caseIDs(current))
			assertHistoricalMembers(t, "interfaces", interfaceIDs(before), interfaceIDs(current))
		})
	}
}

func historicalPackage(t *testing.T, path string) *Package {
	t.Helper()
	p, report := FromFiles(packagehistory.Files(t, path))
	require.Empty(t, report.Errors, report.String())
	record := packagehistory.Record{Name: p.Metadata.Name, Version: p.Metadata.Version, Digest: p.Digest}
	require.Contains(t, packagehistory.HistoricalRecords(t), record, "snapshot uses the original import digest")
	require.Contains(t, packagehistory.CurrentRecords(t), record, "historical version remains readable with its original digest")
	return p
}

func assertHistoricalMembers(t *testing.T, kind string, before, current []string) {
	t.Helper()
	require.GreaterOrEqual(t, len(current), len(before), kind+" coverage cannot shrink")
	remaining := map[string]int{}
	for _, id := range current {
		remaining[id]++
	}
	for _, id := range before {
		require.Positive(t, remaining[id], "historical %s member missing: %s", kind, id)
		remaining[id]--
	}
}

func operationIDs(p *Package) (ids []string) {
	for _, op := range p.Operations {
		ids = append(ids, op.ID)
	}
	return
}
func datasetIDs(p *Package) (ids []string) {
	for _, ds := range p.Datasets {
		ids = append(ids, ds.ID)
	}
	return
}
func bindingIDs(p *Package) (ids []string) {
	for _, binding := range p.Bindings {
		ids = append(ids, binding.Capability)
	}
	return
}
func caseIDs(p *Package) (ids []string) {
	for _, c := range p.Cases {
		ids = append(ids, c.Name+"|"+c.Operation+"|"+c.Dataset+"|"+c.Capability)
	}
	return
}
func interfaceIDs(p *Package) (ids []string) {
	for _, entry := range p.Interfaces {
		ids = append(ids, entry.Operation)
	}
	return
}

// These historical ledgers must not be refreshed when a package is patched.
func TestR16c0HistoricalEvidenceFrozen(t *testing.T) {
	for path, checksum := range map[string]string{
		"internal/pkgspec/testdata/r15-effective-before.json":             "8e7b348e1e7febdb0b2c9914557dacae8c0c0ef9530acfde0357aa22454fe46d",
		"internal/pkgspec/testdata/s1-version-history.json":               "69d41d2ef62e459ea6ce82201650ebfb0c312c23ad2788c6270e37b44c183e61",
		"internal/pkgspec/testdata/s1-threatbook-rewrites.json":           "8e9e5445f5b6fbb1639bc5a82e4d000bdfb1c1178de21cddc246df980d77f60a",
		"internal/pkgspec/testdata/catalog-migration.json":                "36ae40255ef09c4c97e18500ad8d7b5fc84fbe2fb97083e21068d609b0eaad48",
		"docs/conversion/s1-qianxin-etc-mapping.json":                     "e412d4b0ed298bf22dffac7ae4b6628c314bd9f52cb0eb25310c2446acbeb045",
		"docs/conversion/s1-sangfor-residual-review.json":                 "3ea6569becf05784235df37eca57f756b806a9b9eaa1ce2ed4762ebe4f43ca0a",
		"docs/rounds/batches/s1-threatbook-evidence/operation-map.json":   "b252e96735d92b0c9dcaa3944a759c68983778d973045ac2aab7ca16a1d93b9c",
		"docs/rounds/batches/s1-threatbook-evidence/residual-review.json": "210a445624a8882b29b745344c6bec09ddc1181888011396b0f940e414424b0f",
		"tools/acceptance/r16a_metadata_revisions.json":                   "0cbeb1d38fb5919e9d4603bc47d95b643a0ccda5a9ef3833f69819da7b32d9ce",
	} {
		data, err := os.ReadFile(filepath.Join(packagehistory.Root(t), path))
		require.NoError(t, err)
		require.Equal(t, checksum, fmt.Sprintf("%x", sha256.Sum256(data)), path)
	}
}
