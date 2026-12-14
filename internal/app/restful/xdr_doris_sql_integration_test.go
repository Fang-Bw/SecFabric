package restful

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/eppmock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func TestXDRDorisSQLAndEPPHTTPFederatedClosedLoop(t *testing.T) {
	t.Setenv("SF_MASTER_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)))

	xdrKinds, err := datakind.LoadXDRBaseline()
	require.NoError(t, err)
	snapBytes, err := json.Marshal(xdrKinds)
	require.NoError(t, err)
	snapPath := filepath.Join(t.TempDir(), "xdr-snapshot.json")
	require.NoError(t, os.WriteFile(snapPath, snapBytes, 0600))

	f := newFixture(t, func(c *Config) {
		c.Catalog.AutoInstallBuiltin = false
		c.Packages.RunTestsOnImport = true
		c.XDRMetadata.Enabled = true
		c.XDRMetadata.DSN = "postgres://127.0.0.1:1/offline_snapshot_test?connect_timeout=1"
		c.XDRMetadata.SnapshotPath = snapPath
	})
	f.loginAndChange()

	// 1. 直接从内嵌目录一键安装 apache-doris 与 qihoo-epp-openapi（自动运行离线黄金测试）。
	f.request("POST", "/api/v1/catalog/apache-doris/install", `{}`, 200)
	f.request("POST", "/api/v1/catalog/qihoo-epp-openapi/install", `{}`, 200)

	// 2. 注入 Doris 内存 SQL 沙箱并同时启动 360 EPP HTTP Mock，验证 HTTP + SQL 异构传输层同场联邦查询。
	dorisPkg, report := pkgspec.Load("../../../packages/siem/apache-doris")
	require.Empty(t, report.Errors)
	var seedSpec *pkgspec.SQLMock
	for _, c := range dorisPkg.Cases {
		if len(c.SQLMock.Schema) > 0 {
			seedSpec = c.SQLMock
			break
		}
	}
	require.NotNil(t, seedSpec)
	sqlOpen, sqlHook, closeSQL, err := pkgtest.NewSQLSandbox(seedSpec, nil)
	require.NoError(t, err)
	defer closeSQL()
	f.app.Services.Executor.SetSQLSandbox(sqlOpen, sqlHook)

	eppServer := httptest.NewServer(eppmock.New(eppmock.Config{
		AppName:   "xdr-fed",
		AppKey:    "fake-epp-key",
		AppSecret: "fake-epp-secret-key-for-federated-test-12345",
		IV:        "a1q86422V5x9m2k1",
	}))
	defer eppServer.Close()

	// 创建 Apache Doris SQL 设备并执行连通与版本探针。
	dorisBody, _ := json.Marshal(map[string]any{
		"name":           "Apache-Doris-DW",
		"packageName":    "apache-doris",
		"packageVersion": "1.1.0",
		"labels": map[string]string{
			"sf.role":         "xdr-internal",
			"xdr.data_domain": "prod-dw",
		},
		"config": map[string]any{
			"host":     "127.0.0.1",
			"port":     9030,
			"database": "sec_dw",
			"username": "doris_ro",
		},
		"secrets": map[string]any{
			"password": "fake-doris-ro-secret",
		},
	})
	dorisDev, _ := f.request("POST", "/api/v1/devices", string(dorisBody), 200)
	dorisID := idPath(dorisDev["id"])
	dorisProbe, _ := f.request("POST", "/api/v1/devices/"+dorisID+"/probe", `{}`, 200)
	require.Equal(t, true, dorisProbe["success"])
	require.Equal(t, "5.7.99-Doris-2.1.7", dorisProbe["productVersion"])

	// 创建 360 EPP HTTP 设备。
	eppBody, _ := json.Marshal(map[string]any{
		"name":           "360-EPP-Center",
		"packageName":    "qihoo-epp-openapi",
		"packageVersion": "1.0.0",
		"labels": map[string]string{
			"xdr.data_domain": "prod-dw",
		},
		"config": map[string]any{
			"base_url":   eppServer.URL,
			"tls_verify": true,
			"app_name":   "xdr-fed",
		},
		"secrets": map[string]any{
			"app_key":    "fake-epp-key",
			"app_secret": "fake-epp-secret-key-for-federated-test-12345",
			"iv":         "a1q86422V5x9m2k1",
		},
	})
	f.request("POST", "/api/v1/devices", string(eppBody), 200)

	tok, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"xdr-sql-agent","scopes":["device:read","query:execute","data:search"]}`, 200)
	headers := []string{"Authorization", "Bearer " + tok["secret"].(string)}

	// 3. 跨 HTTP (360 EPP) + SQL (Apache Doris) 并发执行标准只读能力 device.health。
	capResp, _ := f.request("POST", "/oapi/v1/query/capability", `{"capability":"device.health","input":{}}`, 200, headers...)
	require.Len(t, capResp["results"].([]any), 2)

	// 4. 跨 HTTP + SQL 并发执行联邦资产实体检索（manage_object），同时拉回两边 Linux 服务器资产并统一标准化。
	fedHosts, _ := f.request("POST", "/oapi/v1/data/search", `{
		"kind": "manage_object",
		"query_build_params": [
			{"build_type": "and", "filters": [{"field_key": "os_type", "option_key": "=", "content": ["linux"]}]}
		],
		"result_fields": ["agent_ip", "host_name", "source_product", "host_connection_status"]
	}`, 200, headers...)
	require.Equal(t, "complete", fedHosts["status"])
	require.Len(t, fedHosts["sources"].([]any), 2)
	rows := fedHosts["rows"].([]any)
	require.GreaterOrEqual(t, len(rows), 3)
	products := map[string]bool{}
	for _, item := range rows {
		products[item.(map[string]any)["source_product"].(string)] = true
	}
	require.True(t, products["doris"], "federated results must include Apache Doris SQL rows")
	require.True(t, products["epp-openapi"], "federated results must include 360 EPP HTTP rows")

	// 5. 验证 Doris 软件资产数据集按 agent_ip 参数化下推查询与告警时间窗下推查询。
	dorisSoft, _ := f.request("POST", "/oapi/v1/data/search", `{
		"kind": "asset",
		"categories": ["asset_install_pkg"],
		"query_build_params": [
			{"build_type": "and", "filters": [{"field_key": "agent_ip", "option_key": "=", "content": ["192.0.2.31"]}]}
		],
		"result_fields": ["agent_ip", "host_name", "pkg_name", "version", "source_product"]
	}`, 200, headers...)
	require.Equal(t, "complete", dorisSoft["status"])
	softRows := dorisSoft["rows"].([]any)
	require.Len(t, softRows, 1)
	require.Equal(t, "openssl", softRows[0].(map[string]any)["pkg_name"])
	require.Equal(t, "doris", softRows[0].(map[string]any)["source_product"])

	// 6. 验证 doris-events 在 XDR 模式下的共存与 event 日志检索，以及 anti-loop/maxTimeSpan 护栏。
	dorisEvents, _ := f.request("POST", "/oapi/v1/data/search", `{
		"kind": "event",
		"time": {"earliest": "2026-10-08T03:00:00Z", "latest": "2026-10-08T05:00:00Z"},
		"q": "host_ip=\"192.0.2.31\""
	}`, 200, headers...)
	require.Equal(t, "complete", dorisEvents["status"])
	require.EqualValues(t, 2, dorisEvents["matchedDevices"])
	evRows := dorisEvents["rows"].([]any)
	require.Len(t, evRows, 1)
	require.Equal(t, "bash", evRows[0].(map[string]any)["pname"])

	// 6a. OAPI 分页事件与数据源目录接口校验。
	evPage, _ := f.request("GET", "/oapi/v1/data/searches/"+dorisEvents["id"].(string)+"/events?page=1&pageSize=10", "", 200, headers...)
	require.EqualValues(t, 1, evPage["total"])

	evSources, _ := f.request("GET", "/oapi/v1/data/sources?kind=event", "", 200, headers...)
	require.EqualValues(t, 1, evSources["total"])
	evSrcItems := evSources["sources"].([]any)
	require.Len(t, evSrcItems, 1)
	require.Equal(t, "apache", evSrcItems[0].(map[string]any)["vendor"])

	// 6b. 反回路筛选：xdr.data_domain=prod-dw 且 excludeLabels sf.role=xdr-internal 时只命中 360 EPP。
	antiLoopResp, _ := f.request("POST", "/oapi/v1/data/search", `{
		"kind": "manage_object",
		"selector": {
			"labels": {"xdr.data_domain": "prod-dw"},
			"excludeLabels": {"sf.role": "xdr-internal"}
		},
		"result_fields": ["agent_ip", "host_name", "source_product"]
	}`, 200, headers...)
	require.Equal(t, "complete", antiLoopResp["status"])
	require.EqualValues(t, 1, antiLoopResp["matchedDevices"])
	antiRows := antiLoopResp["rows"].([]any)
	require.NotEmpty(t, antiRows)
	for _, item := range antiRows {
		require.Equal(t, "epp-openapi", item.(map[string]any)["source_product"])
	}

	// 6c. doris-events maxTimeSpan (168h) 护栏阻断。
	spanExceeded, _ := f.request("POST", "/oapi/v1/data/search", `{
		"kind": "event",
		"selector": {"deviceIds": [`+dorisID+`]},
		"time": {"earliest": "2026-09-25T00:00:00Z", "latest": "2026-10-08T05:00:00Z"}
	}`, 200, headers...)
	require.Equal(t, true, spanExceeded["partial"])
	spanSources := spanExceeded["sources"].([]any)
	require.Len(t, spanSources, 1)
	require.Equal(t, "time_range_exceeded", spanSources[0].(map[string]any)["status"])
	require.Equal(t, "SF_TIME_RANGE_EXCEEDED", spanSources[0].(map[string]any)["errorCode"])
}
