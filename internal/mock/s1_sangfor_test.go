package mock_test

import (
	"context"
	"github.com/JimWen/secfabric/internal/testutil/packagehistory"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestS1SangforStandardPackages(t *testing.T) {
	packages := []struct {
		path, version, firmware string
		rows                    int
	}{
		{"edr/sangfor-edr", "1.0.4", "unspecified", 5},
		{"firewall/sangfor-af-v8-0-35r1", "1.0.3", "8.0.35R1", 1},
		{"firewall/sangfor-af-v8-0-45", "1.0.3", "8.0.45", 0},
		{"firewall/sangfor-af-v8-0-48", "1.0.9", "8.0.48", 4},
		{"firewall/sangfor-af-v8-0-85", "1.0.9", "8.0.85", 4},
		{"firewall/sangfor-af-v8-0-95", "1.0.3", "8.0.95", 4},
		{"firewall/sangfor-af-v8-0-106", "1.0.5", "8.0.106", 0},
		{"identity/sangfor-atrust-v3", "1.0.8", "3", 8},
		{"ndr/sangfor-sip", "1.0.2", "unspecified", 7},
		{"ndr/sangfor-xdr-apps-api", "1.0.1", "unspecified", 7},
		{"ndr/sangfor-xdr-v2-0-45", "0.1.5", "2.0.45", 0},
		{"ndr/sangfor-xdr-v2-2", "1.0.5", "2.2", 2},
	}
	semanticID := regexp.MustCompile(`^[a-z][a-z0-9_]*\.[a-z][a-z0-9_]*$`)
	for _, tc := range packages {
		t.Run(tc.path, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", tc.path))
			require.Empty(t, report.Errors)
			require.Equal(t, filepath.Base(tc.path), p.Metadata.Name)
			packagehistory.RequireCurrent(t, p.Metadata.Name, p.Metadata.Version, p.Digest, tc.version)
			require.Equal(t, tc.firmware, p.Metadata.ProductVersions)
			require.Equal(t, "深信服（Sangfor）", p.Catalog.Vendor.Title["zh"])
			_, err := mock.New(p.Catalog.Mock, mock.Options{Seed: 1, Credential: "fake-s1-key"})
			require.NoError(t, err)
			rows := 0
			for _, c := range p.Cases {
				if c.Expect.Rows != nil {
					rows++
				}
			}
			require.GreaterOrEqual(t, rows, tc.rows, "retain all row assertions")
			for _, op := range p.Operations {
				require.Regexp(t, semanticID, op.ID)
				require.NotEmpty(t, op.Title["zh"])
				require.NotEqual(t, op.Title["zh"], op.Title["en"])
			}
			result := pkgtest.Run(context.Background(), p, "")
			for _, c := range result.Cases {
				require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
			}
		})
	}
}

func TestS1SangforRetiredCatalogPaths(t *testing.T) {
	for _, path := range []string{"edr/sangfor-edr-webcli", "ndr/sangfor-xdr"} {
		_, err := os.Stat(filepath.Join("../../packages", path))
		require.True(t, os.IsNotExist(err), "retired package must not remain installable: %s", path)
	}
	for _, definition := range mock.List() {
		if definition.ID == "edr/sangfor-edr-webcli" || definition.ID == "ndr/sangfor-xdr" {
			require.Nil(t, definition.Demo, "retired catalog identity must not create an orphan demo")
		}
	}
}

func TestS1SangforDuplicateOperationsMerged(t *testing.T) {
	for path, count := range map[string]int{"ndr/sangfor-sip": 9, "edr/sangfor-edr": 14, "ndr/sangfor-xdr-v2-2": 26} {
		p, report := pkgspec.Load(filepath.Join("../../packages", path))
		require.Empty(t, report.Errors)
		require.GreaterOrEqual(t, len(p.Operations), count, path)
	}
}

func TestS1SangforEDRContractCoverage(t *testing.T) {
	p, report := pkgspec.Load("../../packages/edr/sangfor-edr")
	require.Empty(t, report.Errors)
	covered := map[string]bool{}
	for _, c := range p.Cases {
		covered[c.Operation] = true
		if ds, ok := p.Dataset(c.Dataset); ok {
			covered[ds.Operation] = true
		}
	}
	for _, op := range p.Operations {
		require.True(t, covered[op.ID], "missing EDR contract: %s", op.ID)
	}
}

func TestS1SangforSourceCoordinatesAndUnsupportedLogin(t *testing.T) {
	coordinate := regexp.MustCompile(`^flocks@[a-f0-9]{40}:[^# ;]+#sangfor_[a-z0-9_]+\.[a-z0-9_]+$`)
	for _, path := range []string{"firewall/sangfor-af-v8-0-48", "firewall/sangfor-af-v8-0-85"} {
		p, report := pkgspec.Load(filepath.Join("../../packages", path))
		require.Empty(t, report.Errors)
		for _, op := range p.Operations {
			if strings.HasPrefix(op.SourceRef, "flocks@") {
				require.Regexp(t, coordinate, op.SourceRef, op.ID)
			}
		}
	}
	p, report := pkgspec.Load("../../packages/edr/sangfor-edr")
	require.Empty(t, report.Errors)
	found := false
	for _, classification := range p.Interfaces {
		if classification.Operation == "browser_login.unsupported" {
			found = true
			require.Equal(t, "hidden", classification.Class)
		}
	}
	require.True(t, found, "unsupported login must not imply an executable session check")
}
