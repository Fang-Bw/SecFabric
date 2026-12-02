package flocks

import (
	"context"
	conv "github.com/JimWen/secfabric/internal/convert"
	"github.com/stretchr/testify/require"
	"path/filepath"
	"testing"
)

func TestPinnedGapAttributionDistinguishesFilesFromExtractorLimits(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		body, response, converter int
	}{
		{"onesig_v2_5_3_D20250710", 8, 31, 3}, {"onesig_v2_5_3_D20260321", 8, 31, 3},
		{"360_waf_v5_5", 1, 1, 44}, {"360_fw_v5_5", 0, 0, 11},
		{"sangfor_af_v8_0_48", 0, 0, 2}, {"sangfor_af_v8_0_85", 0, 0, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, r, err := (Converter{}).Convert(context.Background(), conv.Source{Path: filepath.Join(referenceDir(t, false), tc.name)}, conv.Options{})
			require.NoError(t, err)
			counts := map[string]int{}
			for _, entry := range r.Entries {
				if entry.Note || entry.Status != conv.Unsupported {
					continue
				}
				counts[entry.GapType]++
				counts[entry.Category]++
				require.NotEqual(t, conv.PluginRequired, entry.Category)
			}
			require.Equal(t, tc.body, counts["body"])
			require.Equal(t, tc.response, counts["response"])
			require.Equal(t, tc.body+tc.response, counts["protocol-gap"])
			require.Equal(t, tc.converter, counts["converter-gap"])
			require.Equal(t, "mapped", r.AuthStatus)
			require.Equal(t, "static", r.PathSource)
		})
	}
}

func TestHuaweiSignedPackageRequiresAKSKAndReportsUnmappedTokenAlternative(t *testing.T) {
	p, r, err := (Converter{}).Convert(context.Background(), conv.Source{Path: filepath.Join(referenceDir(t, false), "huaweicloud_waf_v39")}, conv.Options{})
	require.NoError(t, err)
	require.NotContains(t, p.Connector.Credentials["properties"], "token")
	require.Contains(t, p.Connector.Credentials["required"], "ak")
	require.Contains(t, p.Connector.Credentials["required"], "sk")
	require.Greater(t, r.Summary.Gaps[conv.ConverterGap], 0)
	require.Contains(t, string(p.Files["README.md"]), "X-Auth-Token")
}
