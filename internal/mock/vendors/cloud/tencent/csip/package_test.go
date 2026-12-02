package mockvendor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

const packagePath = "../../../../../../packages/cloud/tencent-csip"

func loadPackage(t *testing.T) *pkgspec.Package {
	t.Helper()
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	return p
}

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestPackageCoversEveryRPCAndOfflineContract(t *testing.T) {
	p := loadPackage(t)
	require.GreaterOrEqual(t, len(p.Operations), 151)
	require.GreaterOrEqual(t, len(p.Interfaces), 151)
	for _, classification := range p.Interfaces {
		require.Equal(t, "confirmed", classification.Status, classification.Operation)
		require.NotEmpty(t, classification.Note, classification.Operation)
	}
	results := pkgtest.Run(context.Background(), p, "")
	require.GreaterOrEqual(t, len(results.Cases), 155)
	for _, result := range results.Cases {
		require.Equal(t, "PASS", result.Status, "%s: %s", result.Name, result.Message)
	}
}

func TestSignedPackageAgainstIndependentMock(t *testing.T) {
	p := loadPackage(t)
	p.Connector.HTTP.RateLimit = pkgspec.RateLimit{RPS: 10000, Burst: 10000}
	server := httptest.NewServer(New(29, "fake-csip-key"))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	device := executor.Device{ID: "csip", PackageRef: p, Config: map[string]any{"base_url": server.URL, "region": "ap-test", "version": "2022-11-21"}, Secret: map[string]any{"secret_id": "fake-mock-ak", "secret_key": "fake-csip-key", "token": "fake-temporary-token"}}
	for _, op := range p.Operations {
		if isHidden(p, op.ID) {
			continue
		}
		input := map[string]any{"payload": map[string]any{}}
		if op.ID == "invokereadonlyaction" {
			input["action"] = "DescribeCSIPRiskStatistics"
		}
		result, err := e.Invoke(context.Background(), device, op.ID, input)
		require.NoError(t, err, op.ID)
		require.NotEmpty(t, result.Data, op.ID)
	}
	result, err := e.Invoke(context.Background(), device, "describecvmassets", map[string]any{"payload": map[string]any{"Filter": map[string]any{"Limit": 2, "Offset": 1}}})
	require.NoError(t, err)
	require.Len(t, result.Items, 2)
	require.Equal(t, "fake-instance-29-2", result.Items[0].(map[string]any)["AssetId"])
	allAssets, err := e.Invoke(context.Background(), device, "cvm.assets.list", nil)
	require.NoError(t, err)
	require.Len(t, allAssets.Items, 205)
	require.Equal(t, 3, allAssets.Pages)
	require.Equal(t, "fake-instance-29-205", allAssets.Items[204].(map[string]any)["AssetId"])
	dataset, ok := p.Dataset("cvm-assets")
	require.True(t, ok)
	fixed := time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC)
	row, err := dataset.Normalize(expr.WithNow(context.Background(), fixed), result.Items[0])
	require.NoError(t, err)
	require.Equal(t, fixed.Format(time.RFC3339), row["event_time"])
	require.Equal(t, "fake-instance-29-2", row["x-tencent.asset_id"])
	stats, err := runner.New(e).Execute(context.Background(), device, "x-tencent.risk.statistics.read", nil, 0)
	require.NoError(t, err)
	require.EqualValues(t, 3, stats.Data.(map[string]any)["VULTotal"])
	device.Secret["secret_key"] = "fake-wrong-key"
	_, err = e.Invoke(context.Background(), device, "describecvmassets", nil)
	require.Error(t, err)
}

func TestSensitiveRPCsCannotBypassHiddenBoundary(t *testing.T) {
	p := loadPackage(t)
	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits++ }))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "hidden", PackageRef: p, Config: map[string]any{"base_url": server.URL}, Secret: map[string]any{"secret_id": "fake-id", "secret_key": "fake-key"}}
	for _, action := range []string{"DescribeDspmAssetLoginCredential", "DescribeKeySandboxCredential", "DescribeKeySandboxCredentialList", "DescribeAssumeRole"} {
		_, err := e.Invoke(context.Background(), d, "invokereadonlyaction", map[string]any{"action": action})
		require.Error(t, err, action)
	}
	_, err := e.Invoke(context.Background(), d, "describekeysandboxcredential", nil)
	require.Error(t, err)
	_, err = e.Invoke(context.Background(), d, "invokereadonlyaction", map[string]any{"action": "DeleteAsset"})
	require.Error(t, err)
	require.Zero(t, hits)
}

func isHidden(p *pkgspec.Package, id string) bool {
	for _, in := range p.Interfaces {
		if in.Operation == id {
			return in.Class == "hidden"
		}
	}
	return false
}
