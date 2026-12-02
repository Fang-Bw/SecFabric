package mock_test

import (
	"context"
	"github.com/JimWen/secfabric/internal/testutil/packagehistory"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func TestC1ThreatBookPackageContracts(t *testing.T) {
	for _, path := range []string{
		"ndr/threatbook-tdp-v3-3-10",
		"edr/threatbook-onesec-v2-8-2",
		"apt-sandbox/threatbook-onesandbox-v3",
	} {
		t.Run(path, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", path))
			require.Empty(t, report.Errors, report.String())
			version := "1.0.6"
			if path == "apt-sandbox/threatbook-onesandbox-v3" {
				version = "1.0.3"
			}
			packagehistory.RequireCurrent(t, p.Metadata.Name, p.Metadata.Version, p.Digest, version)
			require.Contains(t, p.Catalog.Sources, "flocks")
			require.NotEmpty(t, p.Operations)
			// These handlers unwrap data but do not establish record fields or times.
			historical, historicalReport := pkgspec.FromFiles(packagehistory.Files(t, path))
			require.Empty(t, historicalReport.Errors, historicalReport.String())
			require.Empty(t, historical.Datasets, "D33 forbids inventing fields from request filters")
			h, err := mock.New(p.Catalog.Mock, mock.Options{Seed: 42, Credential: "fake-c1-credential"})
			require.NoError(t, err)
			require.NotNil(t, h)
			result := pkgtest.Run(context.Background(), p, "")
			require.NotEmpty(t, result.Cases)
			for _, c := range result.Cases {
				require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
			}
		})
	}
}
