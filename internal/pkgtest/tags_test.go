package pkgtest_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestGeneratedTagsAndCountsSurvivePassedFailedAndMutationCases(t *testing.T) {
	p, r := pkgspec.Load(testutil.PackagePath(t))
	require.Empty(t, r.Errors)
	p.Cases[0].Tags = []string{"generated", "request-shape"}
	p.Cases[1].Tags = []string{"generated"}
	p.Cases[1].Expect.Assert = "false"
	skipped := -1
	for i, c := range p.Cases {
		if c.Capability == "network.block_ip" {
			skipped = i
		}
	}
	require.GreaterOrEqual(t, skipped, 0)
	p.Cases[skipped].Tags = []string{"generated"}
	result := pkgtest.Run(context.Background(), p, "")
	raw, err := json.Marshal(result)
	require.NoError(t, err)
	var wire map[string]any
	require.NoError(t, json.Unmarshal(raw, &wire))
	require.EqualValues(t, 3, wire["generated"])
	require.EqualValues(t, len(p.Cases)-3, wire["manual"])
	rows := wire["cases"].([]any)
	for _, i := range []int{0, 1, skipped} {
		require.Contains(t, rows[i].(map[string]any)["tags"], "generated")
	}
	require.Equal(t, "PASS", rows[0].(map[string]any)["status"])
	require.Equal(t, "FAIL", rows[1].(map[string]any)["status"])
	require.Equal(t, "PASS", rows[skipped].(map[string]any)["status"])
}
