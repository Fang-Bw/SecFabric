package pkgspec_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

type catalogMigrationRow struct {
	Path, Destination                         string
	Operations, Capabilities, Datasets, Cases []string
}

type catalogS1Rewrite struct {
	OldPath, NewPath  string
	Operations, Cases map[string]string
}

func TestCatalogMigrationPreservesEveryOperationBindingDatasetAndCase(t *testing.T) {
	raw, err := os.ReadFile("testdata/catalog-migration.json")
	require.NoError(t, err)
	var rows []catalogMigrationRow
	require.NoError(t, json.Unmarshal(raw, &rows))
	var rewrites struct {
		Packages []catalogS1Rewrite
	}
	mapping, err := os.ReadFile("../../docs/conversion/s1-qianxin-etc-mapping.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(mapping, &rewrites))
	for _, row := range rows {
		t.Run(row.Path, func(t *testing.T) {
			row = retargetS1CatalogRow(t, row, rewrites.Packages)
			p, r := pkgspec.Load(filepath.Join("../..", row.Destination))
			require.Empty(t, r.Errors, r.String())
			for _, id := range row.Operations {
				_, ok := p.Operation(id)
				require.True(t, ok, id)
			}
			for _, id := range row.Capabilities {
				found := false
				for _, b := range p.Bindings {
					found = found || b.Capability == id
				}
				require.True(t, found, id)
			}
			for _, id := range row.Datasets {
				_, ok := p.Dataset(id)
				require.True(t, ok, id)
			}
			tests := pkgtest.Run(context.Background(), p, "")
			require.True(t, tests.Success, "%+v", tests.Cases)
			results := map[string]bool{}
			for _, c := range tests.Cases {
				results[c.Name+":"+c.Status] = true
			}
			for _, c := range row.Cases {
				require.True(t, results[c], c)
			}
		})
	}
}

func retargetS1CatalogRow(t *testing.T, row catalogMigrationRow, rewrites []catalogS1Rewrite) catalogMigrationRow {
	t.Helper()
	for _, rewrite := range rewrites {
		if row.Destination != "packages/"+rewrite.OldPath {
			continue
		}
		row.Destination = "packages/" + rewrite.NewPath
		for i, id := range row.Operations {
			require.Contains(t, rewrite.Operations, id)
			row.Operations[i] = rewrite.Operations[id]
		}
		for i, result := range row.Cases {
			separator := strings.LastIndex(result, ":")
			require.Positive(t, separator)
			name, status := result[:separator], result[separator:]
			require.Contains(t, rewrite.Cases, name)
			row.Cases[i] = rewrite.Cases[name] + status
		}
		break
	}
	return row
}
