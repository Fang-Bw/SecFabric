package flocks

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	conv "github.com/JimWen/secfabric/internal/convert"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func TestAllPinnedPluginsConvertAndRun(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join(referenceDir(t, false), "*"))
	require.NoError(t, err)
	require.Len(t, dirs, 13)
	counts := map[string]int{"chaitin_safeline_waf_v1_0_0": 82, "chaitin_dongjian_v2_8": 121, "chaitin_muyun_api_v3": 778, "sangfor_atrust_v3": 96, "secgate3600_v3_6_6_0": 400}
	for _, dir := range dirs {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			p, r, err := (Converter{}).Convert(context.Background(), conv.Source{Path: dir}, conv.Options{})
			require.NoError(t, err)
			require.NotEmpty(t, p.Operations)
			if n, ok := counts[filepath.Base(dir)]; ok {
				require.Equal(t, n, r.Summary.SourceEntries)
				require.Equal(t, n, r.Summary.Converted)
				require.NotEqual(t, "none", p.Connector.Auth.Type)
			}
			require.Equal(t, len(p.Cases), r.Summary.GeneratedCases)
			for _, c := range p.Cases {
				require.Contains(t, c.Tags, "generated")
			}
			require.True(t, pkgtest.Run(context.Background(), p, "").Success)
			require.Contains(t, string(p.Files["README.md"]), conv.GeneratedNotice)
			require.Contains(t, p.Metadata.Source.Ref, Commit+":")
			compareReferenceHashes(t, r.Source, p.Files)
			t.Logf("%s source=%d converted=%d generated=%d gaps=%v", p.Metadata.Name, r.Summary.SourceEntries, r.Summary.Converted, r.Summary.GeneratedCases, r.Summary.Gaps)
		})
	}
}
func TestMalformedFlocksInputFails(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "_provider.yaml"), []byte("name: [bad"), 0600))
	_, _, err := (Converter{}).Convert(context.Background(), conv.Source{Path: dir}, conv.Options{})
	require.Error(t, err)
}
