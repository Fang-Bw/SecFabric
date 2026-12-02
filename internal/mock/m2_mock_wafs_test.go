package mock_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/mockaudit"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

var m2WAFPackages = []string{"waf/cloudflare-waf", "waf/leadsec-waf", "waf/imperva-waf-gateway-v13-6-90", "waf/f5-awaf", "gateway/leadsec-tam"}

func TestM2WAFAuditCoverage(t *testing.T) {
	for _, name := range m2WAFPackages {
		t.Run(name, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", name))
			require.Empty(t, report.Errors, report.String())
			result := mockaudit.AuditPackage(context.Background(), catalog.Entry{ID: p.Metadata.Name, Version: p.Metadata.Version}, p)
			for _, check := range result.Checks {
				t.Logf("%s %s status=%s reason=%s rows=%d requests=%d phases=%v", check.Kind, check.ID, check.Status, check.Reason, check.Rows, check.Requests, check.Phases)
				t.Run(check.Kind+"/"+check.ID, func(t *testing.T) {
					if check.Kind == "mutation" && (check.ID == "network.unblock_ip" || check.ID == "x-leadsec.blacklist.add") {
						require.Equal(t, "rollback_unavailable", check.Reason)
						require.NotEmpty(t, check.Note)
						execute := "ok"
						if name == "waf/cloudflare-waf" {
							execute = "not_exercised"
						}
						require.Equal(t, []mockaudit.Phase{{Name: "plan", Status: "ok"}, {Name: "execute", Status: execute}, {Name: "verify", Status: "ok"}, {Name: "rollback", Status: "unavailable"}}, check.Phases)
						return
					}
					require.Equal(t, "ok", check.Status, "%+v", check)
					require.Zero(t, check.MappingErrors)
					if check.Kind == "dataset" && name != "waf/imperva-waf-gateway-v13-6-90" {
						require.GreaterOrEqual(t, check.Rows, 2)
					}
					if check.ID == "allowlist.read" || check.ID == "blocklist.read" {
						require.GreaterOrEqual(t, check.Rows, 2)
					}
				})
			}
		})
	}
}

func m2WAFDevice(t *testing.T, name string) (*executor.Executor, executor.Device, *atomic.Int32) {
	t.Helper()
	p, report := pkgspec.Load(filepath.Join("../../packages", name))
	require.Empty(t, report.Errors, report.String())
	h, err := mock.New(p.Catalog.Mock, mock.Options{Seed: 42, Credential: "fake-m2-waf-credential"})
	require.NoError(t, err)
	writes := &atomic.Int32{}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.URL.Path != "/mgmt/shared/authn/login" && r.URL.Path != "/api/mgr/login" && r.URL.Path != "/SecureSphere/api/v1/auth/session" {
			writes.Add(1)
		}
		h.ServeHTTP(w, r)
	}))
	t.Cleanup(upstream.Close)
	var config, secret map[string]any
	for _, definition := range mock.List() {
		if definition.ID == p.Catalog.Mock {
			config, secret = definition.Demo.Credentials(p, upstream.URL, "fake-m2-waf-credential")
		}
	}
	require.NotNil(t, config)
	config["interface_verified"] = true
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	return e, executor.Device{ID: name, PackageRef: p, Config: config, Secret: secret}, writes
}

func TestM2WAFHealthProjection(t *testing.T) {
	for _, name := range m2WAFPackages[:3] {
		t.Run(name, func(t *testing.T) {
			e, d, _ := m2WAFDevice(t, name)
			out, err := runner.New(e).Execute(context.Background(), d, "device.health", nil, 0)
			require.NoError(t, err)
			data := out.Data.(map[string]any)
			require.Contains(t, data, "raw")
			require.NotEmpty(t, data["raw"])
			encoded, err := json.Marshal(data)
			require.NoError(t, err)
			require.NotContains(t, string(encoded), "fake-m2-waf-credential")
			require.NotContains(t, string(encoded), "fake-b2-session")
		})
	}
}

func TestM2ImpervaConfiguredGroupContainsSyntheticMembers(t *testing.T) {
	e, d, _ := m2WAFDevice(t, "waf/imperva-waf-gateway-v13-6-90")
	result, err := e.Invoke(context.Background(), d, "group.read", nil)
	require.NoError(t, err)
	rows := result.Data.(map[string]any)["entries"].([]any)
	require.Len(t, rows, 2)
	for _, row := range rows {
		require.Contains(t, []string{"198.51.100.241", "198.51.100.242"}, row.(map[string]any)["ipAddressFrom"])
	}
}

func TestM2WAFSeededCloudflarePaginationAndEmptyScope(t *testing.T) {
	e, d, _ := m2WAFDevice(t, "waf/cloudflare-waf")
	for i := range d.PackageRef.Operations {
		if d.PackageRef.Operations[i].Pagination != nil {
			d.PackageRef.Operations[i].Pagination.PageSize = 1
		}
	}
	result, err := e.Invoke(context.Background(), d, "rules.list", map[string]any{})
	require.NoError(t, err)
	require.Len(t, result.Items, 4)
	require.False(t, result.Truncated)
	seen := map[string]bool{}
	for _, raw := range result.Items {
		row := raw.(map[string]any)
		id := row["id"].(string)
		require.False(t, seen[id], "pagination duplicated a row")
		seen[id] = true
		require.Contains(t, []string{"198.51.100.241", "198.51.100.242", "198.51.100.243", "198.51.100.244"}, row["configuration"].(map[string]any)["value"])
	}
	d.Config["scope_id"] = "empty-synthetic-zone"
	empty, err := e.Invoke(context.Background(), d, "rules.list", map[string]any{})
	require.NoError(t, err)
	require.Empty(t, empty.Items)
}

func TestM2WAFWriteLifecycleUsesRealMutations(t *testing.T) {
	for _, name := range []string{"waf/cloudflare-waf", "waf/f5-awaf"} {
		t.Run(name, func(t *testing.T) {
			e, d, writes := m2WAFDevice(t, name)
			r := runner.New(e)
			ctx := context.Background()
			input := map[string]any{"ip": "203.0.113.79", "reason": "fake M2 lifecycle"}
			read := func(n int) {
				out, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": input["ip"]}, 0)
				require.NoError(t, err)
				require.Len(t, out.Items, n)
			}
			read(0)
			_, err := r.Plan(ctx, d, "network.block_ip", input)
			require.NoError(t, err)
			require.Zero(t, writes.Load(), "plan must remain read only")
			blocked, err := r.Apply(ctx, d, "network.block_ip", input, nil)
			require.NoError(t, err)
			require.True(t, blocked.Verified)
			require.Positive(t, writes.Load())
			read(1)
			beforeRollback := writes.Load()
			_, err = r.Rollback(ctx, d, "network.block_ip", blocked, nil)
			require.NoError(t, err)
			require.Greater(t, writes.Load(), beforeRollback)
			read(0)
			// An unblock must remove a rule created through its real governed prerequisite.
			_, err = r.Apply(ctx, d, "network.block_ip", input, nil)
			require.NoError(t, err)
			read(1)
			beforePlan := writes.Load()
			_, err = r.Plan(ctx, d, "network.unblock_ip", input)
			require.NoError(t, err)
			require.Equal(t, beforePlan, writes.Load())
			removed, err := r.Apply(ctx, d, "network.unblock_ip", input, nil)
			require.NoError(t, err)
			require.True(t, removed.Verified)
			require.Greater(t, writes.Load(), beforePlan)
			require.True(t, m2WAFExecutedOperation(removed.Steps, "rules.delete") || m2WAFExecutedOperation(removed.Steps, "exception.delete"))
			read(0)
			beforeUnavailable := writes.Load()
			_, err = r.Rollback(ctx, d, "network.unblock_ip", removed, nil)
			require.ErrorContains(t, err, "SF_ROLLBACK_UNAVAILABLE")
			require.Equal(t, beforeUnavailable, writes.Load())
			baseline, err := r.Execute(ctx, d, "blocklist.read", nil, 0)
			require.NoError(t, err)
			require.Len(t, baseline.Items, 2, "unrelated synthetic rules survive lifecycle")
			d.Config["interface_verified"] = false
			_, err = r.Plan(ctx, d, "network.block_ip", input)
			require.ErrorContains(t, err, "SF_PRECHECK_FAILED")
		})
	}
}

func m2WAFExecutedOperation(steps []runner.StepRecord, operation string) bool {
	for _, step := range steps {
		if step.Operation == operation && step.Status == "succeeded" {
			return true
		}
	}
	return false
}

func TestM2LeadsecRulesReferenceExistingAddressObjects(t *testing.T) {
	e, d, _ := m2WAFDevice(t, "waf/leadsec-waf")
	ctx := context.Background()
	options, err := e.Invoke(ctx, d, "access.options", nil)
	require.NoError(t, err)
	objects := options.Data.(map[string]any)["data"].(map[string]any)["addr"].(map[string]any)["obj"].([]any)
	require.Len(t, objects, 4)
	names := map[string]bool{}
	for _, item := range objects {
		names[item.(map[string]any)["name"].(string)] = true
	}
	for _, operation := range []string{"blacklist.list", "whitelist.list"} {
		result, err := e.Invoke(ctx, d, operation, nil)
		require.NoError(t, err)
		require.Len(t, result.Items, 2)
		for _, row := range result.Items {
			require.True(t, names[row.(map[string]any)["src_addrobj"].(string)], "rule source must reference a native address object")
		}
		again, err := e.Invoke(ctx, d, operation, nil)
		require.NoError(t, err)
		require.Equal(t, result.Items, again.Items)
	}
}

func TestM2WAFOfflinePackageCases(t *testing.T) {
	for _, name := range m2WAFPackages {
		t.Run(name, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", name))
			require.Empty(t, report.Errors, report.String())
			result := pkgtest.Run(context.Background(), p, "")
			require.NotEmpty(t, result.Cases)
			for _, c := range result.Cases {
				require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
			}
			for _, dataset := range p.Datasets {
				found := false
				for _, c := range p.Cases {
					if c.Dataset != dataset.ID {
						continue
					}
					found = true
					minimum := 2
					if name == "waf/imperva-waf-gateway-v13-6-90" {
						minimum = 1
					}
					require.GreaterOrEqual(t, len(c.Expect.Rows), minimum, dataset.ID)
				}
				require.True(t, found, dataset.ID)
			}
		})
	}
}
