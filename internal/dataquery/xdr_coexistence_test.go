package dataquery_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/dataquery"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/demo/firewall"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/secret"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestXDRCoexistenceExcludeLabelsMatchedDevicesAndLimits(t *testing.T) {
	f := testutil.Setup(t)
	reg := registry.New(f.DB, f.Auth, false)
	key, err := secret.New(bytes.Repeat([]byte{7}, 32))
	require.NoError(t, err)
	exec := executor.New(executor.Options{RetryDelay: time.Millisecond})
	t.Cleanup(exec.Close)
	devices := device.New(f.DB, f.Auth, reg, key, exec)

	// 构建一个同时提供 event(带 maxTimeSpan=24h 限制) 的测试设备包。
	pkgDir := testutil.PackageCopy(t, func(files map[string][]byte) {
		var manifest struct {
			Interfaces []map[string]any `json:"interfaces"`
		}
		require.NoError(t, json.Unmarshal(files["interfaces.yaml"], &manifest))
		for _, entry := range manifest.Interfaces {
			if entry["class"] == "capability" || entry["class"] == "device-status" {
				continue
			}
			entry["class"] = "raw"
			delete(entry, "target")
		}
		encoded, err := json.Marshal(manifest)
		require.NoError(t, err)
		files["interfaces.yaml"] = encoded
		files["tests/cases/datasets.yaml"] = []byte(`cases:
- name: dataset mapping
  dataset: edr-events
  mock: []
  expect: {success: true, rows: []}
`)
		files["datasets.yaml"] = []byte(`datasets:
- id: edr-events
  kind: event
  data_types: [process_start]
  operation: blocklist.list
  time: {field: event_time, pushdown: {from: "${q.time.from}"}}
  limits: {maxRows: 100, maxTimeSpan: 24h}
  map:
    event_time: "now"
    data_type: "'process_start'"
    pname: "r.ip"
`)
	})
	_, rep := pkgspec.Load(pkgDir)
	require.Empty(t, rep.Errors, rep.String())
	meta, err := reg.Import(f.Context, pkgDir)
	require.NoError(t, err)

	var hits atomic.Int32
	fw := firewall.New(firewall.Options{Username: "demo", Password: "fake-coexist-password"})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/blocklist" {
			hits.Add(1)
		}
		fw.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)

	dVendor, err := devices.Create(f.Context, device.WriteInput{
		Name:           "third-party-edr",
		PackageName:    meta.Package.Name,
		PackageVersion: meta.Package.Version,
		Labels:         map[string]string{"sf.role": "vendor", "zone": "prod"},
		Config:         map[string]any{"base_url": server.URL, "username": "demo"},
		Secrets:        map[string]any{"password": "fake-coexist-password"},
	})
	require.NoError(t, err)

	_, err = devices.Create(f.Context, device.WriteInput{
		Name:           "xdr-internal-store",
		PackageName:    meta.Package.Name,
		PackageVersion: meta.Package.Version,
		Labels:         map[string]string{"sf.role": "xdr-internal", "zone": "prod"},
		Config:         map[string]any{"base_url": server.URL, "username": "demo"},
		Secrets:        map[string]any{"password": "fake-coexist-password"},
	})
	require.NoError(t, err)

	xdrBaseline, err := datakind.LoadXDRBaseline()
	require.NoError(t, err)

	svc := dataquery.New(f.DB, f.Auth, devices, exec, dataquery.Options{KindsProvider: func(context.Context) ([]datakind.Kind, error) {
		return xdrBaseline, nil
	}})

	// 1. 验证 XDR 模式与非重叠内置类型（如 event/config/intel）共存，且屏蔽 superseded 内置类型（alert/vulnerability/risk）。
	kinds, err := svc.Kinds(f.Context)
	require.NoError(t, err)
	kindKeys := make(map[string]bool, len(kinds))
	for _, k := range kinds {
		kindKeys[k.Key] = true
	}
	for _, want := range []string{"manage_object", "asset", "vul", "detect", "baseline", "event", "config", "intel"} {
		require.True(t, kindKeys[want], "expected kind %q when XDR provider is active", want)
	}
	for _, superseded := range []string{"alert", "vulnerability", "risk"} {
		require.False(t, kindKeys[superseded], "superseded builtin kind %q must stay hidden in XDR mode", superseded)
	}

	// 2. 验证 Sources() 返回 DeviceLabels、Vendor、MaxTimeSpan。
	srcCatalog, err := svc.Sources(f.Context, "event", "")
	require.NoError(t, err)
	require.Equal(t, 2, srcCatalog.Total)
	require.Equal(t, "24h", srcCatalog.Sources[0].MaxTimeSpan)
	require.NotEmpty(t, srcCatalog.Sources[0].Vendor)
	require.NotEmpty(t, srcCatalog.Sources[0].DeviceLabels["sf.role"])

	// 3. 验证 ExcludeLabels 排除 xdr-internal 节点并正确填充 MatchedDevices。
	res, err := svc.Search(f.Context, dataquery.Request{
		Kind:     "event",
		Selector: query.Selector{ExcludeLabels: map[string]string{"sf.role": "xdr-internal"}},
		Time:     filter.TimeSpec{Earliest: "-1h", Latest: "now"},
	})
	require.NoError(t, err)
	require.Equal(t, 1, res.MatchedDevices)
	require.Len(t, res.Sources, 1)
	require.Equal(t, dVendor.ID, res.Sources[0].DeviceID)
	require.False(t, res.Partial)

	// 4. 验证超出数据集 limits.maxTimeSpan (24h) 时直接截断拒绝并标记 partial，不发请求到设备。
	beforeHits := hits.Load()
	exceeded, err := svc.Search(f.Context, dataquery.Request{
		Kind:     "event",
		Selector: query.Selector{DeviceIDs: []int64{dVendor.ID}},
		Time:     filter.TimeSpec{Earliest: "-72h", Latest: "now"},
	})
	require.NoError(t, err)
	require.Equal(t, beforeHits, hits.Load(), "maxTimeSpan check must short-circuit before hitting upstream")
	require.True(t, exceeded.Partial)
	require.Len(t, exceeded.Sources, 1)
	require.Equal(t, "time_range_exceeded", exceeded.Sources[0].Status)
	require.Equal(t, "SF_TIME_RANGE_EXCEEDED", exceeded.Sources[0].ErrorCode)
}

func TestDatasetRequireTimePushdownGuard(t *testing.T) {
	f := testutil.Setup(t)
	reg := registry.New(f.DB, f.Auth, false)
	key, err := secret.New(bytes.Repeat([]byte{8}, 32))
	require.NoError(t, err)
	exec := executor.New(executor.Options{RetryDelay: time.Millisecond})
	t.Cleanup(exec.Close)
	devices := device.New(f.DB, f.Auth, reg, key, exec)

	// 历史范围或禁用时间下推时若设置 requireTimePushdown=true 应触发 SF_FILTER_REQUIRED。
	pkgDir := testutil.PackageCopy(t, func(files map[string][]byte) {
		var manifest struct {
			Interfaces []map[string]any `json:"interfaces"`
		}
		require.NoError(t, json.Unmarshal(files["interfaces.yaml"], &manifest))
		for _, entry := range manifest.Interfaces {
			if entry["class"] == "capability" || entry["class"] == "device-status" {
				continue
			}
			entry["class"] = "raw"
			delete(entry, "target")
		}
		encoded, err := json.Marshal(manifest)
		require.NoError(t, err)
		files["interfaces.yaml"] = encoded
		files["tests/cases/datasets.yaml"] = []byte(`cases:
- name: dataset mapping
  dataset: events
  mock: []
  expect: {success: true, rows: []}
`)
		files["datasets.yaml"] = []byte(`datasets:
- id: events
  kind: event
  data_types: [process_start]
  operation: blocklist.list
  time: {field: event_time, pushdown: {from: "${q.time.from}"}}
  limits: {maxRows: 100, requireTimePushdown: true}
  map:
    event_time: "now"
    data_type: "'process_start'"
`)
	})
	_, rep := pkgspec.Load(pkgDir)
	require.Empty(t, rep.Errors, rep.String())
	meta, err := reg.Import(f.Context, pkgDir)
	require.NoError(t, err)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{}})
	}))
	t.Cleanup(server.Close)
	_, err = devices.Create(f.Context, device.WriteInput{
		Name:           "time-guard-device",
		PackageName:    meta.Package.Name,
		PackageVersion: meta.Package.Version,
		Config:         map[string]any{"base_url": server.URL, "username": "demo"},
		Secrets:        map[string]any{"password": "fake-guard-password"},
	})
	require.NoError(t, err)
	svc := dataquery.New(f.DB, f.Auth, devices, exec, dataquery.Options{DisablePushdown: true})
	res, err := svc.Search(f.Context, dataquery.Request{
		Kind: "event",
		Time: filter.TimeSpec{Earliest: "-48h", Latest: "-24h"},
	})
	require.NoError(t, err)
	require.True(t, res.Partial)
	require.Len(t, res.Sources, 1)
	require.Equal(t, "filter_required", res.Sources[0].Status)
	require.Equal(t, "SF_FILTER_REQUIRED", res.Sources[0].ErrorCode)
}
