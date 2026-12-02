package mockvendor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	tar "github.com/JimWen/secfabric/internal/mock/vendors/apt-sandbox/venus/tar"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestIPSUnsupportedBackupImportIsHiddenBeforeAuthentication(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ids-ips/venus-ips-v6079")
	require.Empty(t, report.Errors, report.String())
	var calls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer upstream.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "ips-hidden-import", PackageRef: p,
		Config: map[string]any{"base_url": upstream.URL, "username": "demo"},
		Secret: map[string]any{"password": "fake-venus-password"}}
	for _, input := range []map[string]any{nil, {"body": map[string]any{}}, {"body": "fake-binary-content"}} {
		_, err := e.Invoke(context.Background(), d, "importbackup", input)
		require.ErrorContains(t, err, "SF_OPERATION_NOT_FOUND")
	}
	require.Zero(t, calls.Load(), "hidden upload must not authenticate or send a request")
}

func TestVenusOfflineAndConfirmedInterfaces(t *testing.T) {
	for _, tc := range []struct {
		path  string
		count int
	}{{"ids-ips/venus-ips-v6079", 45}, {"apt-sandbox/venus-tar", 12}} {
		t.Run(tc.path, func(t *testing.T) {
			p, report := pkgspec.Load("../../../../../../packages/" + tc.path)
			require.Empty(t, report.Errors, report.String())
			require.GreaterOrEqual(t, len(p.Operations), tc.count)
			require.GreaterOrEqual(t, len(p.Interfaces), tc.count)
			if tc.path == "apt-sandbox/venus-tar" {
				op, ok := p.Operation("logout")
				require.True(t, ok)
				require.Equal(t, "mutation", op.Kind, "GET logout changes authentication state")
			}
			for _, in := range p.Interfaces {
				require.Equal(t, "confirmed", in.Status)
				require.NotEmpty(t, in.Note)
			}
			result := pkgtest.Run(context.Background(), p, "")
			require.GreaterOrEqual(t, len(result.Cases), tc.count)
			for _, c := range result.Cases {
				require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
			}
		})
	}
}

func TestTARCurrentAssetsAndCaptchaSession(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/apt-sandbox/venus-tar")
	require.Empty(t, report.Errors, report.String())
	upstream := httptest.NewServer(tar.New(17, "fake-venus-password"))
	defer upstream.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "tar", PackageRef: p, Config: map[string]any{"base_url": upstream.URL, "username": "demo", "check_code": "fake-code"}, Secret: map[string]any{"password": "fake-venus-password"}}
	result, err := e.Invoke(context.Background(), d, "listassets", nil)
	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	dataset, ok := p.Dataset("assets")
	require.True(t, ok)
	row, err := dataset.Normalize(expr.WithNow(context.Background(), time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC)), result.Items[0])
	require.NoError(t, err)
	require.Equal(t, "2026-10-07T00:00:00Z", row["event_time"])
	require.Equal(t, "fixture-asset-17", row["host_name"])
	d.Secret["password"] = "fake-bad-password"
	d.ID = "bad"
	_, err = e.Invoke(context.Background(), d, "listassets", nil)
	require.Error(t, err)
}

func TestIPSBlockDomainPlanVerifiesAndPreservesPriorState(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ids-ips/venus-ips-v6079")
	require.Empty(t, report.Errors, report.String())
	upstream := httptest.NewServer(New(17, "fake-venus-password"))
	defer upstream.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "ips", PackageRef: p, Config: map[string]any{"base_url": upstream.URL, "username": "demo", "interface_verified": true}, Secret: map[string]any{"password": "fake-venus-password"}}
	r := runner.New(e)
	before, err := r.Execute(context.Background(), d, "blocklist.read", nil, 0)
	require.NoError(t, err)
	require.Empty(t, before.Items)
	input := map[string]any{"domain": "blocked.example", "end_time": 60, "reason": "offline verification"}
	result, err := r.Apply(context.Background(), d, "x-venus.domain.block", input, nil)
	require.NoError(t, err)
	require.Equal(t, true, result.Output.(map[string]any)["applied"])
	after, err := r.Execute(context.Background(), d, "blocklist.read", nil, 0)
	require.NoError(t, err)
	require.Len(t, after.Items, 1)
	_, err = r.Apply(context.Background(), d, "x-venus.domain.block", input, nil)
	require.NoError(t, err)
	after, err = r.Execute(context.Background(), d, "blocklist.read", nil, 0)
	require.NoError(t, err)
	require.Len(t, after.Items, 1)
}
