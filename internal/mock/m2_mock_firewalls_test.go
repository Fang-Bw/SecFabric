package mock_test

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/mockaudit"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

var m2FirewallPackages = []string{
	"firewall/hillstone-fw-v5-5-r4", "firewall/hillstone-fw-v5-5-r6", "firewall/hillstone-fw-v5-5-r10",
	"waf/hillstone-waf-v5-5-r12", "firewall/dptech-fw-v4-6-10", "edr/dptech-eds",
	"ids-ips/dptech-umc-ads-v5-3-29", "firewall/fortinet-fw", "waf/fortinet-waf",
}

func m2FirewallDevice(t *testing.T, path string) (*executor.Executor, executor.Device, *atomic.Int32) {
	t.Helper()
	p, report := pkgspec.Load(filepath.Join("../../packages", path))
	require.Empty(t, report.Errors, report.String())
	h, err := mock.New(p.Catalog.Mock, mock.Options{Seed: 42, Credential: "fake-m2-firewall-password"})
	require.NoError(t, err)
	writes := &atomic.Int32{}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut || r.Method == http.MethodDelete {
			writes.Add(1)
		}
		h.ServeHTTP(w, r)
	})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := listener.Addr().(*net.TCPAddr).Port
	if port >= 8080 && port <= 8083 {
		_ = listener.Close()
		t.Fatal("reserved user-instance port allocated")
	}
	server := httptest.NewUnstartedServer(handler)
	_ = server.Listener.Close()
	server.Listener = listener
	server.Start()
	t.Cleanup(server.Close)
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	config := map[string]any{"base_url": server.URL, "username": "demo", "lang": "zh_CN", "tls_verify": true, "managed_group": "secfabric-deny", "policy_name": "secfabric-deny", "interface_verified": true, "block_group_enforced": true, "book_name": "secfabric-blocks", "managed_book": true, "book_enforced": true, "vdom": "", "group_name": "secfabric-managed"}
	secret := map[string]any{"password": "fake-m2-firewall-password", "token": "fake-m2-firewall-password", "api_token": "fake-m2-firewall-password"}
	if path == "waf/hillstone-waf-v5-5-r12" {
		delete(secret, "api_token")
	}
	return e, executor.Device{ID: path, PackageRef: p, Config: config, Secret: secret}, writes
}

// Removing neutral inventory must make reads empty while preserving story isolation.
func TestM2FirewallNeutralBlocklists(t *testing.T) {
	for _, path := range []string{"firewall/hillstone-fw-v5-5-r6", "firewall/hillstone-fw-v5-5-r10", "firewall/dptech-fw-v4-6-10", "ids-ips/dptech-umc-ads-v5-3-29", "waf/fortinet-waf"} {
		t.Run(path, func(t *testing.T) {
			e, d, _ := m2FirewallDevice(t, path)
			r := runner.New(e)
			out, err := r.Execute(context.Background(), d, "blocklist.read", nil, 0)
			require.NoError(t, err)
			require.Len(t, out.Items, 2)
			for _, target := range []string{"192.0.2.223", "203.0.113.66", "203.0.113.79"} {
				out, err = r.Execute(context.Background(), d, "blocklist.read", map[string]any{"target": target}, 0)
				require.NoError(t, err)
				require.Empty(t, out.Items, "story target must be created by a request")
			}
		})
	}
}

func TestM2HillstoneWAFDatasetsHaveTwoNormalizedRows(t *testing.T) {
	e, d, _ := m2FirewallDevice(t, "waf/hillstone-waf-v5-5-r12")
	ctx := expr.WithNow(context.Background(), time.Date(2026, 10, 9, 0, 0, 0, 0, time.UTC))
	for _, dataset := range d.PackageRef.Datasets {
		t.Run(dataset.ID, func(t *testing.T) {
			out, err := e.Invoke(ctx, d, dataset.Operation, nil)
			require.NoError(t, err)
			require.Len(t, out.Items, 2)
			for _, row := range out.Items {
				_, err := dataset.Normalize(ctx, row)
				require.NoError(t, err)
			}
		})
	}
}

func TestM2UMCNeutralPoliciesCrossPages(t *testing.T) {
	e, d, _ := m2FirewallDevice(t, "ids-ips/dptech-umc-ads-v5-3-29")
	for i := range d.PackageRef.Operations {
		if d.PackageRef.Operations[i].Pagination != nil {
			d.PackageRef.Operations[i].Pagination.PageSize = 1
		}
	}
	out, err := e.Invoke(context.Background(), d, "blacklist.list", nil)
	require.NoError(t, err)
	require.Len(t, out.Items, 2)
	require.Equal(t, 3, out.Pages, "two full pages plus the terminal empty page")
	require.NotEqual(t, out.Items[0], out.Items[1])
}

func TestM2FirewallAuditOutcomes(t *testing.T) {
	for _, path := range m2FirewallPackages {
		t.Run(path, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", path))
			require.Empty(t, report.Errors, report.String())
			result := mockaudit.AuditPackage(context.Background(), catalog.Entry{ID: p.Metadata.Name, Path: path, Version: p.Metadata.Version}, p)
			for _, check := range result.Checks {
				exception := m2FirewallAuditException(path, check)
				if exception != "" {
					require.Equal(t, exception, check.Reason, check.ID)
					continue
				}
				require.Equal(t, "ok", check.Status, "%s: %s", check.ID, check.Reason)
			}
		})
	}
}

func m2FirewallAuditException(path string, c mockaudit.Check) string {
	if path == "edr/dptech-eds" && c.Kind == "probe" {
		return "probe_unavailable"
	}
	if path == "firewall/fortinet-fw" && c.Kind != "mock" {
		return "not_found"
	}
	if path == "waf/fortinet-waf" && c.Kind == "mutation" {
		return "rollback_unavailable"
	}
	if c.ID == "network.unblock_ip" || c.ID == "network.address_group.remove_member" {
		return "write_not_exercised"
	}
	return ""
}

func TestM2FirewallOfflinePackages(t *testing.T) {
	for _, path := range m2FirewallPackages {
		t.Run(path, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", path))
			require.Empty(t, report.Errors, report.String())
			for _, c := range pkgtest.Run(context.Background(), p, "").Cases {
				require.Equal(t, "PASS", c.Status, fmt.Sprintf("%s: %s", c.Name, c.Message))
			}
		})
	}
}

func TestM2HillstoneWAFTwoRowGoldenEvidence(t *testing.T) {
	p, report := pkgspec.Load("../../packages/waf/hillstone-waf-v5-5-r12")
	require.Empty(t, report.Errors, report.String())
	for _, dataset := range p.Datasets {
		t.Run(dataset.ID, func(t *testing.T) {
			covered := false
			for _, c := range p.Cases {
				if c.Dataset == dataset.ID && len(c.Expect.Rows) >= 2 {
					covered = true
				}
			}
			require.True(t, covered, "each list mapping needs two independent golden rows")
		})
	}
}

func TestM2FirewallRemovalUsesActualWriteAndRollback(t *testing.T) {
	for _, path := range []string{"firewall/hillstone-fw-v5-5-r6", "firewall/hillstone-fw-v5-5-r10", "firewall/dptech-fw-v4-6-10"} {
		for _, member := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/member=%v", path, member), func(t *testing.T) {
				e, d, writes := m2FirewallDevice(t, path)
				r := runner.New(e)
				ctx := context.Background()
				add, remove := "network.block_ip", "network.unblock_ip"
				input := map[string]any{"ip": "192.0.2.223", "reason": "fake-m2-lifecycle"}
				if member {
					add, remove = "network.address_group.add_member", "network.address_group.remove_member"
					input = map[string]any{"group": "secfabric-deny", "member": "192.0.2.223", "reason": "fake-m2-lifecycle"}
				}
				read := func(n int) {
					out, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": "192.0.2.223"}, 0)
					require.NoError(t, err)
					require.Len(t, out.Items, n)
				}
				read(0)
				d.Config["interface_verified"] = false
				_, err := r.Plan(ctx, d, add, input)
				require.ErrorContains(t, err, "SF_PRECHECK_FAILED")
				require.Zero(t, writes.Load())
				d.Config["interface_verified"] = true
				_, err = r.Plan(ctx, d, add, input)
				require.NoError(t, err)
				require.Zero(t, writes.Load(), "plan must remain readonly")
				added, err := r.Apply(ctx, d, add, input, nil)
				require.NoError(t, err)
				require.True(t, added.Verified)
				require.EqualValues(t, 1, writes.Load())
				read(1)
				removed, err := r.Apply(ctx, d, remove, input, nil)
				require.NoError(t, err)
				require.True(t, removed.Verified)
				require.EqualValues(t, 2, writes.Load(), "remove must issue a real update")
				read(0)
				restored, err := r.Rollback(ctx, d, remove, removed, nil)
				require.NoError(t, err)
				require.False(t, restored.Drift)
				require.EqualValues(t, 3, writes.Load(), "rollback must issue a real restore")
				read(1)
				_, err = r.Rollback(ctx, d, add, added, nil)
				require.NoError(t, err)
				require.EqualValues(t, 4, writes.Load())
				read(0)
				all, err := r.Execute(ctx, d, "blocklist.read", nil, 0)
				require.NoError(t, err)
				require.Len(t, all.Items, 2, "neutral inventory must survive all changes")
			})
		}
	}
}

func TestM2FortinetGroupReadsRequireRealSetup(t *testing.T) {
	e, d, _ := m2FirewallDevice(t, "firewall/fortinet-fw")
	ctx := expr.WithNow(context.Background(), time.Date(2026, 10, 9, 0, 0, 0, 0, time.UTC))
	_, err := e.Invoke(ctx, d, d.PackageRef.Probe.Operation, d.PackageRef.Probe.Input)
	require.Error(t, err, "missing group is a real 404, not a fabricated successful probe")
	dataset, ok := d.PackageRef.Dataset("config-address-group")
	require.True(t, ok)
	for _, name := range []string{"secfabric-managed", "secfabric-second"} {
		_, err = e.Invoke(ctx, d, "group.create", map[string]any{"group": name, "members": []any{}})
		require.NoError(t, err)
		rows, err := e.Invoke(ctx, d, dataset.Operation, map[string]any{"group": name})
		require.NoError(t, err)
		require.Len(t, rows.Items, 1, "the endpoint is a named object lookup")
		normalized, err := dataset.Normalize(ctx, rows.Items[0])
		require.NoError(t, err)
		require.Equal(t, name, normalized["object_name"])
		d.Config["group_name"] = name
		result, err := runner.New(e).Execute(ctx, d, "network.address_group.read", nil, 0)
		require.NoError(t, err)
		require.Len(t, result.Items, 1)
	}
	_, err = e.Invoke(ctx, d, d.PackageRef.Probe.Operation, d.PackageRef.Probe.Input)
	require.NoError(t, err)
}

func TestM2FortinetWAFL2LifecycleAndRollbackBoundary(t *testing.T) {
	e, d, _ := m2FirewallDevice(t, "waf/fortinet-waf")
	ctx, r := context.Background(), runner.New(e)
	input := map[string]any{"ip": "192.0.2.223", "reason": "fake-m2-fortiweb-lifecycle"}
	for _, capability := range []string{"network.block_ip", "network.unblock_ip"} {
		planned, err := r.Plan(ctx, d, capability, input)
		require.NoError(t, err)
		require.Equal(t, "planned", planned.Status)
		state, err := r.Apply(ctx, d, capability, input, nil)
		require.NoError(t, err)
		require.True(t, state.Verified)
		applied := false
		for _, step := range state.Steps {
			if step.ID == "patch" && step.Status == "succeeded" {
				applied = true
			}
		}
		require.True(t, applied, "both create and delete must execute, not skip")
		_, err = r.Rollback(ctx, d, capability, state, nil)
		require.ErrorContains(t, err, "SF_ROLLBACK_UNAVAILABLE")
	}
	rows, err := r.Execute(ctx, d, "blocklist.read", nil, 0)
	require.NoError(t, err)
	require.Len(t, rows.Items, 2)
}
