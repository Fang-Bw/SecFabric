package mock_test

import (
	"context"
	"encoding/json"
	"github.com/JimWen/secfabric/internal/testutil/packagehistory"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

const huaweiPackage = "../../packages/waf/huaweicloud-waf"

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestR12bRevisedScopeAndOfflineCases(t *testing.T) {
	for _, path := range []string{"firewall/qihoo360-firewall-v5-5", "waf/qihoo360-waf-v5-5", "waf/huaweicloud-waf"} {
		t.Run(path, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", path))
			require.Empty(t, report.Errors, report.String())
			historical, historicalReport := pkgspec.FromFiles(packagehistory.Files(t, path))
			require.Empty(t, historicalReport.Errors, historicalReport.String())
			if strings.Contains(path, "360-") {
				require.NotContains(t, p.Catalog.Tags, "deferred")
				require.Zero(t, pkgspec.Classify(historical).Confirmed)
				require.Empty(t, historical.Bindings)
				require.Empty(t, historical.Datasets)
			} else {
				require.Equal(t, 26, pkgspec.Classify(historical).Confirmed)
				require.GreaterOrEqual(t, len(p.Datasets), 3)
				require.GreaterOrEqual(t, len(p.Bindings), 6)
				require.NotContains(t, historical.Catalog.Sources, "vendor-docs")
				for _, d := range historical.Datasets {
					require.Equal(t, "config", d.Kind)
					require.Contains(t, []string{"octobus-impl", "octobus-parity"}, d.FieldSource)
				}
			}
			result := pkgtest.Run(context.Background(), p, "")
			for _, c := range result.Cases {
				require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
			}
		})
	}
}

func huaweiDevice(t *testing.T, wrappers ...func(http.Handler) http.Handler) (*executor.Executor, executor.Device) {
	t.Helper()
	p, report := pkgspec.Load(huaweiPackage)
	require.Empty(t, report.Errors, report.String())
	h, err := mock.New("waf/huaweicloud-waf", mock.Options{Seed: 42, Credential: "fake-r12b-key"})
	require.NoError(t, err)
	var handler http.Handler = h
	for _, wrap := range wrappers {
		handler = wrap(handler)
	}
	s := httptest.NewServer(handler)
	t.Cleanup(s.Close)
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	return e, executor.Device{ID: "r12b", PackageRef: p, Config: map[string]any{"base_url": s.URL, "project_id": "fake-project", "policy_id": "fake-policy", "tls_verify": true, "interface_verified": true, "policy_enforced": true}, Secret: map[string]any{"ak": "fake-mock-ak", "sk": "fake-r12b-key"}}
}

func TestR12bHuaweiReferenceMappingsAndPagination(t *testing.T) {
	e, d := huaweiDevice(t)
	for i := range d.PackageRef.Operations {
		if d.PackageRef.Operations[i].Pagination != nil {
			d.PackageRef.Operations[i].Pagination.PageSize = 17
		}
	}
	for _, ds := range d.PackageRef.Datasets {
		result, err := e.Invoke(context.Background(), d, ds.Operation, nil)
		require.NoError(t, err, ds.ID)
		require.NotEmpty(t, result.Items)
		for _, row := range result.Items {
			_, err = ds.Normalize(context.Background(), row)
			require.NoError(t, err, ds.ID)
		}
	}
	sites, err := e.Invoke(context.Background(), d, "host.list", nil)
	require.NoError(t, err)
	require.Len(t, sites.Items, 60)
	require.Equal(t, 4, sites.Pages)
	for _, id := range []string{"waf.site.read", "waf.rule.read", "blocklist.read", "allowlist.read"} {
		out, err := runner.New(e).Execute(context.Background(), d, id, nil, 0)
		require.NoError(t, err, id)
		if id == "allowlist.read" {
			require.Empty(t, out.Items, "the story attacker must not be pre-allowed")
		} else {
			require.NotEmpty(t, out.Items, id)
		}
	}
}

func TestR12bHuaweiMutationLifecycle(t *testing.T) {
	e, d := huaweiDevice(t)
	for i := range d.PackageRef.Operations {
		if d.PackageRef.Operations[i].Pagination != nil {
			d.PackageRef.Operations[i].Pagination.PageSize = 17
		}
	}
	r := runner.New(e)
	ctx := context.Background()
	cap := map[string]any{"ip": "192.0.2.222", "reason": "fake-r12b-test"}
	state, err := r.Apply(ctx, d, "network.block_ip", cap, nil)
	require.NoError(t, err)
	require.True(t, state.Verified)
	require.NotNil(t, state.Before)
	require.Len(t, state.Before.(map[string]any)["items"], 60)
	repeated, err := r.Apply(ctx, d, "network.block_ip", cap, nil)
	require.NoError(t, err)
	_, err = r.Rollback(ctx, d, "network.block_ip", repeated, nil)
	require.NoError(t, err)
	blocked, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": cap["ip"]}, 0)
	require.NoError(t, err)
	require.Len(t, blocked.Items, 1)
	undone, err := r.Apply(ctx, d, "network.unblock_ip", cap, nil)
	require.NoError(t, err)
	require.True(t, undone.Verified)
	saved, err := json.Marshal(undone)
	require.NoError(t, err)
	var recovered runner.MutationState
	require.NoError(t, json.Unmarshal(saved, &recovered))
	_, err = runner.New(e).Rollback(ctx, d, "network.unblock_ip", recovered, nil)
	require.NoError(t, err)
	restored, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": cap["ip"]}, 0)
	require.NoError(t, err)
	require.Len(t, restored.Items, 1)
	// A recreated rule has a new server ID. The first block's rollback must not delete it.
	_, err = r.Rollback(ctx, d, "network.block_ip", state, nil)
	require.NoError(t, err)
	restored, err = r.Execute(ctx, d, "blocklist.read", map[string]any{"target": cap["ip"]}, 0)
	require.NoError(t, err)
	require.Len(t, restored.Items, 1)
	d.Config["interface_verified"] = false
	_, err = r.Plan(ctx, d, "network.block_ip", cap)
	require.ErrorContains(t, err, "SF_PRECHECK_FAILED")
}

func TestR12bHuaweiTruncatedSnapshotBlocksWrite(t *testing.T) {
	e, d := huaweiDevice(t)
	for i := range d.PackageRef.Operations {
		if d.PackageRef.Operations[i].Pagination != nil {
			d.PackageRef.Operations[i].Pagination.PageSize = 17
			d.PackageRef.Operations[i].Pagination.MaxPages = 1
		}
	}
	state, err := runner.New(e).Apply(context.Background(), d, "network.block_ip", map[string]any{"ip": "192.0.2.222", "reason": "fake-test"}, nil)
	require.ErrorContains(t, err, "SF_PRECHECK_FAILED")
	require.Equal(t, "precheck_failed", state.Status)
	for _, step := range state.Steps {
		require.Equal(t, "snapshot", step.Phase)
	}
}

func TestR12bHuaweiRollbackRefusesIncompleteInventory(t *testing.T) {
	e, d := huaweiDevice(t)
	r := runner.New(e)
	ctx := context.Background()
	state, err := r.Apply(ctx, d, "network.block_ip", map[string]any{"ip": "192.0.2.220", "reason": "fake-rollback"}, nil)
	require.NoError(t, err)
	for i := range d.PackageRef.Operations {
		if d.PackageRef.Operations[i].Pagination != nil {
			d.PackageRef.Operations[i].Pagination.PageSize = 17
			d.PackageRef.Operations[i].Pagination.MaxPages = 1
		}
	}
	state, err = r.Rollback(ctx, d, "network.block_ip", state, nil)
	require.Error(t, err)
	require.True(t, state.Drift)
	require.Equal(t, "rollback_failed", state.Status)
}

func TestR12bHuaweiUnblockPreservesUnmanagedAndAllowRules(t *testing.T) {
	e, d := huaweiDevice(t, huaweiAllowFixture(t))
	r := runner.New(e)
	ctx := context.Background()
	_, err := r.Apply(ctx, d, "network.unblock_ip", map[string]any{"ip": "10.20.0.10", "reason": "fake-guard"}, nil)
	require.Error(t, err)
	for _, cap := range []string{"blocklist.read", "allowlist.read"} {
		result, err := r.Execute(ctx, d, cap, map[string]any{"target": "10.20.0.10"}, 0)
		require.NoError(t, err)
		require.Len(t, result.Items, 1)
	}
}

func TestR12bHuaweiBlockRejectsAllowConflict(t *testing.T) {
	e, d := huaweiDevice(t, huaweiAllowFixture(t))
	r := runner.New(e)
	ctx := context.Background()
	_, err := e.Invoke(ctx, d, "whiteblackip_rule.delete", map[string]any{"rule_id": "fake-rule-00"})
	require.NoError(t, err)
	_, err = r.Apply(ctx, d, "network.block_ip", map[string]any{"ip": "10.20.0.10", "reason": "fake-conflict"}, nil)
	require.Error(t, err)
	allow, err := r.Execute(ctx, d, "allowlist.read", map[string]any{"target": "10.20.0.10"}, 0)
	require.NoError(t, err)
	require.Len(t, allow.Items, 1)
	deny, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": "10.20.0.10"}, 0)
	require.NoError(t, err)
	require.Empty(t, deny.Items)
}

// Conflict tests explicitly inject an allow rule on the final inventory page;
// the default mock world must leave the attack story actionable.
func huaweiAllowFixture(t *testing.T) func(http.Handler) http.Handler {
	t.Helper()
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet || !strings.Contains(r.URL.Path, "/whiteblackip") {
				next.ServeHTTP(w, r)
				return
			}
			recorded := httptest.NewRecorder()
			next.ServeHTTP(recorded, r)
			require.Equal(t, http.StatusOK, recorded.Code)
			var body map[string]any
			require.NoError(t, json.Unmarshal(recorded.Body.Bytes(), &body))
			page, _ := strconv.Atoi(r.URL.Query().Get("page"))
			size, _ := strconv.Atoi(r.URL.Query().Get("pagesize"))
			total := int(body["total"].(float64))
			if page*size > total {
				body["items"] = append(body["items"].([]any), map[string]any{"id": "fake-conflict-allow", "name": "fake-conflict-allow", "addr": "10.20.0.10", "white": 1})
			}
			body["total"] = total + 1
			w.Header().Set("Content-Type", "application/json")
			require.NoError(t, json.NewEncoder(w).Encode(body))
		})
	}
}

func TestR12bHuaweiMissingCreatedIDReportsDrift(t *testing.T) {
	e, d := huaweiDevice(t, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				next.ServeHTTP(w, r)
				return
			}
			recorded := httptest.NewRecorder()
			next.ServeHTTP(recorded, r)
			require.Equal(t, http.StatusOK, recorded.Code)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{}`))
		})
	})
	state, err := runner.New(e).Apply(context.Background(), d, "network.block_ip", map[string]any{"ip": "192.0.2.221", "reason": "fake-missing-id"}, nil)
	require.Error(t, err)
	require.True(t, state.Drift)
	require.Equal(t, "rollback_failed", state.Status)
}

func TestR12bHuaweiVerifyFailureCompensates(t *testing.T) {
	var hideNextRead atomic.Bool
	e, d := huaweiDevice(t, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet && hideNextRead.CompareAndSwap(true, false) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"total":0,"items":[]}`))
				return
			}
			next.ServeHTTP(w, r)
			if r.Method == http.MethodPost {
				hideNextRead.Store(true)
			}
		})
	})
	r := runner.New(e)
	state, err := r.Apply(context.Background(), d, "network.block_ip", map[string]any{"ip": "192.0.2.221", "reason": "fake-verify"}, nil)
	require.ErrorContains(t, err, "SF_VERIFY_FAILED")
	require.False(t, state.Drift)
	require.Equal(t, "failed", state.Status)
	result, err := r.Execute(context.Background(), d, "blocklist.read", map[string]any{"target": "192.0.2.221"}, 0)
	require.NoError(t, err)
	require.Empty(t, result.Items)
}

func TestR12bHuaweiUnblockRejectsDuplicateManagedRules(t *testing.T) {
	e, d := huaweiDevice(t)
	ctx := context.Background()
	for range 2 {
		_, err := e.Invoke(ctx, d, "whiteblackip_rule.create", map[string]any{"ip": "192.0.2.221", "comment": "secfabric:fake-duplicate"})
		require.NoError(t, err)
	}
	r := runner.New(e)
	_, err := r.Apply(ctx, d, "network.unblock_ip", map[string]any{"ip": "192.0.2.221", "reason": "fake-duplicate"}, nil)
	require.Error(t, err)
	result, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": "192.0.2.221"}, 0)
	require.NoError(t, err)
	require.Len(t, result.Items, 2)
}
