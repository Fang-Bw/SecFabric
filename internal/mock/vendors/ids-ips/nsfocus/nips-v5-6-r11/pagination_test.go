package mockvendor

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestNIPSBlocklistReadSignsEachPageAndFindsLaterTarget(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ids-ips/nsfocus-nips-v5-6-r11")
	require.Empty(t, report.Errors, report.String())
	handler := New(17, "fake-pagination-password").(*nipsServer)
	// Only this test creates the large inventory; the shipped mock starts empty.
	for i := int64(1); i <= 6000; i++ {
		handler.entries[i] = map[string]any{"id": i, "name": fmt.Sprintf("10.0.%d.%d", i/256, i%256), "enabled": "1", "threat_type": "9"}
	}
	handler.entries[6001] = map[string]any{"id": 6001, "name": "198.51.100.99", "enabled": "1", "threat_type": "9"}
	server := httptest.NewServer(handler)
	defer server.Close()
	ex := executor.New(executor.Options{})
	defer ex.Close()
	d := executor.Device{ID: "nips-pagination", PackageRef: p, Config: map[string]any{"base_url": server.URL, "username": "fixture-user"}, Secret: map[string]any{"password": "fake-pagination-password"}}

	result, err := runner.New(ex).Execute(context.Background(), d, "blocklist.read", map[string]any{"target": "198.51.100.99"}, 0)
	require.NoError(t, err, "every page must pass the native cookie and signature checks")
	require.False(t, result.Truncated)
	require.Len(t, result.Items, 1, "the target is after the first 6000 native entries")
	require.Equal(t, "198.51.100.99", result.Items[0].(map[string]any)["target"])

	all, err := ex.Invoke(context.Background(), d, "blacklist.list", nil)
	require.NoError(t, err)
	require.Len(t, all.Items, 6001)
	require.Equal(t, 2, all.Pages)
}
