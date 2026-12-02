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

func TestUMCBlocklistReadFindsTargetAfterFirstPage(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ids-ips/dptech-umc-ads-v5-3-29")
	require.Empty(t, report.Errors, report.String())
	server := httptest.NewServer(New(17, "fake-pagination-password"))
	defer server.Close()
	ex := executor.New(executor.Options{})
	defer ex.Close()
	d := executor.Device{ID: "umc-pagination", PackageRef: p, Config: map[string]any{"base_url": server.URL, "username": "fixture-user"}, Secret: map[string]any{"password": "fake-pagination-password"}}
	ips := make([]any, 0, 51)
	for i := 1; i <= 50; i++ {
		ips = append(ips, fmt.Sprintf("192.0.2.%d", i))
	}
	ips = append(ips, "198.51.100.99")
	_, err := ex.Invoke(context.Background(), d, "blacklist.add", map[string]any{"ips": ips})
	require.NoError(t, err)

	result, err := runner.New(ex).Execute(context.Background(), d, "blocklist.read", map[string]any{"target": "198.51.100.99"}, 0)
	require.NoError(t, err)
	require.False(t, result.Truncated)
	require.Len(t, result.Items, 1, "the target is on native page two")
	require.Equal(t, "198.51.100.99", result.Items[0].(map[string]any)["target"])

	all, err := ex.Invoke(context.Background(), d, "blacklist.list", nil)
	require.NoError(t, err)
	require.Len(t, all.Items, 53)
	require.Equal(t, 2, all.Pages)
}
