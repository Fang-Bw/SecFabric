package flocks

import (
	"context"
	"path/filepath"
	"testing"

	conv "github.com/JimWen/secfabric/internal/convert"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func TestBuiltinPluginsConvertAndRun(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join(referenceDir(t, true), "*/_provider.yaml"))
	require.NoError(t, err)
	require.Len(t, dirs, 12)
	for _, file := range dirs {
		dir := filepath.Dir(file)
		t.Run(filepath.Base(dir), func(t *testing.T) {
			p, report, err := (Converter{}).Convert(context.Background(), conv.Source{Path: dir}, conv.Options{})
			require.NoError(t, err)
			require.Contains(t, report.Source, ":.flocks/plugins/tools/device/")
			require.NotContains(t, report.Source, "flockshub")
			require.Positive(t, report.Summary.SourceEntries)
			require.NotEmpty(t, p.Operations)
			result := pkgtest.Run(context.Background(), p, "")
			require.True(t, result.Success, "%+v", result)
			t.Logf("source=%d converted=%d generated=%d gaps=%v", report.Summary.SourceEntries, report.Summary.Converted, report.Summary.GeneratedCases, report.Summary.Gaps)
		})
	}
}

func TestBuiltinOneSIGUsesStrategySigningEvenWithRenamedOutput(t *testing.T) {
	p, _, err := (Converter{}).Convert(context.Background(), conv.Source{Path: filepath.Join(referenceDir(t, true), "onesig_v2_5_3")}, conv.Options{Name: "renamed-strategy"})
	require.NoError(t, err)
	require.Equal(t, "apikey", p.Connector.Auth.Type)
	require.Equal(t, "query", p.Connector.Auth.APIKey.In)
	require.Equal(t, "apikey", p.Connector.Auth.APIKey.Name)
	require.NotContains(t, p.Connector.Credentials["properties"], "password")
	require.True(t, pkgtest.Run(context.Background(), p, "").Success)
}
