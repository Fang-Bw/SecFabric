package qingteng

import (
	"context"
	"encoding/json"
	"github.com/JimWen/secfabric/internal/pkglive"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestWanxiangDocumentedReadCoverageAndHostMapping(t *testing.T) {
	p, r := pkgspec.Load("../../../../../packages/hids/qingteng-hids-v3-4")
	require.Empty(t, r.Errors, r.String())
	require.Equal(t, "万相 Wanxiang v3.4.x", p.Metadata.DisplayName["zh"])
	for _, id := range []string{"asset-host", "asset-process", "asset-port", "asset-account", "asset-pkg", "asset-app", "asset-service", "asset-task", "asset-webapp", "asset-website", "asset-dbinfo", "asset-jar", "asset-kernel", "asset-env", "alert-brutecrack", "alert-abnormallogin", "alert-webshell", "alert-bounceshell", "alert-backdoor", "alert-localrights", "alert-honeypot", "vulnerability-patch", "risk-weakpwd", "risk-system", "baseline-results"} {
		d, ok := p.Dataset(id)
		require.True(t, ok, id)
		require.Equal(t, "vendor-docs", d.FieldSource, id)
	}
	ds, _ := p.Dataset("asset-host")
	row, err := ds.Normalize(context.Background(), map[string]any{"hostname": "lab-node-01", "displayIp": "192.0.2.41", "agentId": "agent-neutral-01", "platform": "Debian 12", "kernelVersion": "6.1", "agentStatus": 0, "agentVersion": "3.4.1", "internalIp": "192.0.2.41", "externalIp": nil})
	require.NoError(t, err)
	require.Equal(t, "lab-node-01", row["host_name"])
	require.Equal(t, true, row["online"])
	require.Equal(t, "linux", row["os_type"])
}

func TestWanxiangPendingAndDriftNeverTriggerUnsafeRollback(t *testing.T) {
	for _, mode := range []string{"pending", "drift"} {
		t.Run(mode, func(t *testing.T) {
			p, r := pkgspec.Load("../../../../../packages/hids/qingteng-hids-v3-4")
			require.Empty(t, r.Errors, r.String())
			h := NewV34(42, "fake-password")
			drift := false
			deletes := 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if req.Method == "DELETE" {
					deletes++
				}
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				if req.Method == "GET" && req.URL.Path == "/external/api/ms-srv/api/segmentation/list" {
					var data record
					require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &data))
					for _, v := range data["rows"].([]any) {
						row := v.(map[string]any)
						if mode == "pending" {
							row["status"] = 1
						}
						if drift {
							row["id"] = "external-replacement"
						}
					}
					send(w, rec.Code, data)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(rec.Code)
				_, _ = w.Write(rec.Body.Bytes())
			}))
			defer s.Close()
			e := executor.New(executor.Options{})
			defer e.Close()
			d := executor.Device{ID: t.Name(), PackageRef: p, Config: map[string]any{"base_url": s.URL, "username": "demo", "tls_verify": true, "system_type": "linux", "interface_verified": true}, Secret: map[string]any{"password": "fake-password"}}
			run := runner.New(e)
			state, err := run.Apply(context.Background(), d, "host.isolate", map[string]any{"host": "192.0.2.41", "mode": "network", "reason": "synthetic review"}, nil)
			if mode == "pending" {
				require.Error(t, err)
				require.False(t, state.Verified)
			} else {
				require.NoError(t, err)
				drift = true
				_, err = run.Rollback(context.Background(), d, "host.isolate", state, nil)
				require.Error(t, err)
			}
			require.Zero(t, deletes)
		})
	}
}

func TestWanxiangEveryDatasetNormalizesIndependentMock(t *testing.T) {
	p, r := pkgspec.Load("../../../../../packages/hids/qingteng-hids-v3-4")
	require.Empty(t, r.Errors, r.String())
	s := httptest.NewServer(NewV34(42, "fake-password"))
	defer s.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: t.Name(), PackageRef: p, Config: map[string]any{"base_url": s.URL, "username": "demo", "tls_verify": true, "system_type": "linux", "baseline_job_id": "job-neutral-01"}, Secret: map[string]any{"password": "fake-password"}}
	for _, ds := range p.Datasets {
		t.Run(ds.ID, func(t *testing.T) {
			result, err := e.Invoke(context.Background(), d, ds.Operation, nil, executor.WithLimit(5))
			require.NoError(t, err)
			require.NotEmpty(t, result.Items)
			for _, raw := range result.Items {
				_, err = ds.Normalize(context.Background(), raw)
				require.NoError(t, err)
			}
		})
	}
}

func TestShenruiDocumentedReadCoverage(t *testing.T) {
	p, r := pkgspec.Load("../../../../../packages/hids/qingteng-hids-v5")
	require.Empty(t, r.Errors, r.String())
	require.Equal(t, "深睿 Shenrui v5.1.5 / 5.1.9", p.Metadata.DisplayName["zh"])
	for _, id := range []string{"asset-host", "asset-agent", "asset-process", "asset-port", "asset-account", "asset-software", "vulnerability-poc", "event-host", "event-definitions", "baseline-results"} {
		d, ok := p.Dataset(id)
		require.True(t, ok, id)
		require.Equal(t, "vendor-docs", d.FieldSource, id)
	}
}

func TestQingtengLiveSuitesAgainstIndependentMocks(t *testing.T) {
	for _, version := range []string{"v3-4", "v5"} {
		t.Run(version, func(t *testing.T) {
			p, validation := pkgspec.Load("../../../../../packages/hids/qingteng-hids-" + version)
			require.Empty(t, validation.Errors, validation.String())
			handler := NewV34(42, "fake-password")
			if version == "v5" {
				handler = NewV5(42, "fake-token")
			}
			server := httptest.NewServer(handler)
			defer server.Close()
			d := executor.Device{Config: map[string]any{"base_url": server.URL, "username": "demo", "system_type": "linux", "tls_verify": true, "baseline_task_id": "task-neutral-01", "baseline_id": "baseline-neutral-01", "asset_account_name": "fake-account-definition"}, Secret: map[string]any{"password": "fake-password"}}
			if version == "v5" {
				delete(d.Config, "username")
				delete(d.Config, "system_type")
				d.Secret = map[string]any{"token": "fake-token"}
			} else {
				delete(d.Config, "baseline_task_id")
				delete(d.Config, "baseline_id")
				delete(d.Config, "asset_account_name")
			}
			report, err := pkglive.Run(context.Background(), p, d, "1.2.3")
			require.NoError(t, err)
			for _, result := range report.Cases {
				require.True(t, result.Success, "%s/%s/%s: %+v", result.Operation, result.Dataset, result.Capability, result)
			}
		})
	}
}

func TestShenruiDetectionFilterUsesRFC3339Boundaries(t *testing.T) {
	e, d := v5Device(t)
	for _, tc := range []struct {
		input map[string]any
		count int
	}{
		{map[string]any{"end_time": time.Now().Add(time.Hour).UTC().Format(time.RFC3339)}, 1},
		{map[string]any{"start_time": time.Now().Add(time.Hour).UTC().Format(time.RFC3339)}, 0},
	} {
		got, err := e.Invoke(context.Background(), d, "detections.list", tc.input)
		require.NoError(t, err)
		require.Len(t, got.Items, tc.count)
	}
}

func TestWanxiangReleaseRestoresOwnedConfiguration(t *testing.T) {
	p, r := pkgspec.Load("../../../../../packages/hids/qingteng-hids-v3-4")
	require.Empty(t, r.Errors, r.String())
	s := httptest.NewServer(NewV34(42, "fake-password"))
	defer s.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: t.Name(), PackageRef: p, Config: map[string]any{"base_url": s.URL, "username": "demo", "system_type": "linux", "tls_verify": true, "interface_verified": true}, Secret: map[string]any{"password": "fake-password"}}
	ctx := context.Background()
	original := map[string]any{"agent_ids": []any{"agent-neutral-01"}, "safe": true, "direction": "out", "ip_list": []any{"192.0.2.10"}, "port_list": []any{"443"}, "remark": "secfabric:managed synthetic-owned-record"}
	_, err := e.Invoke(ctx, d, "isolation.create", original)
	require.NoError(t, err)
	run := runner.New(e)
	state, err := run.Apply(ctx, d, "host.release", map[string]any{"host": "192.0.2.41", "reason": "restore complete mock record"}, nil)
	require.NoError(t, err)
	require.True(t, state.Verified)
	_, err = run.Rollback(ctx, d, "host.release", state, nil)
	require.NoError(t, err)
	restored, err := e.Invoke(ctx, d, "isolation.list", map[string]any{"ip": "192.0.2.41"})
	require.NoError(t, err)
	require.Len(t, restored.Items, 1)
	row := restored.Items[0].(map[string]any)
	require.Equal(t, original["direction"], row["direction"])
	require.Equal(t, original["ip_list"], row["ipList"])
	require.Equal(t, original["port_list"], row["portList"])
	require.Equal(t, original["remark"], row["remark"])
}

func TestShenruiObservedAssetFieldsRemainUseful(t *testing.T) {
	p, r := pkgspec.Load("../../../../../packages/hids/qingteng-hids-v5")
	require.Empty(t, r.Errors, r.String())
	for _, c := range []struct {
		id            string
		raw, expected map[string]any
	}{
		{"asset-port", map[string]any{"_agent_id": "agent-neutral-01", "pname": "synthetic-listener", "pid": 42, "proto": "tcp"}, map[string]any{"pname": "synthetic-listener", "pid": float64(42), "proto": "tcp"}},
		{"asset-software", map[string]any{"_agent_id": "agent-neutral-01", "name": "synthetic-app", "version": "1.2.3", "bin_path": "/opt/synthetic/app"}, map[string]any{"software_name": "synthetic-app", "software_version": "1.2.3", "file_path": "/opt/synthetic/app"}},
	} {
		ds, _ := p.Dataset(c.id)
		normalized, err := ds.Normalize(context.Background(), c.raw)
		require.NoError(t, err)
		for k, v := range c.expected {
			require.EqualValues(t, v, normalized[k], c.id+"/"+k)
		}
	}
}
