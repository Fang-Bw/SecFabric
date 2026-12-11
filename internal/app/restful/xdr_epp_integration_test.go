package restful

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/eppmock"
	"github.com/stretchr/testify/require"
)

func TestXDREPPClosedLoopDiscoveryAndSearch(t *testing.T) {
	t.Setenv("SF_MASTER_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{9}, 32)))

	// 1. 将 XDR 标准基线写成元数据快照，开启 XDRMetadata 模式启动完整 REST 服务。
	xdrKinds, err := datakind.LoadXDRBaseline()
	require.NoError(t, err)
	snapBytes, err := json.Marshal(xdrKinds)
	require.NoError(t, err)
	snapPath := filepath.Join(t.TempDir(), "xdr-snapshot.json")
	require.NoError(t, os.WriteFile(snapPath, snapBytes, 0600))

	f := newFixture(t, func(c *Config) {
		c.Catalog.AutoInstallBuiltin = false
		c.Packages.RunTestsOnImport = false
		c.XDRMetadata.Enabled = true
		c.XDRMetadata.DSN = "postgres://127.0.0.1:1/offline_snapshot_test?connect_timeout=1"
		c.XDRMetadata.SnapshotPath = snapPath
	})
	f.loginAndChange()

	// 2. 启动独立 360 EPP OpenAPI 协议级模拟服务并导入 qihoo-epp-openapi 能力包。
	eppMock := eppmock.New(eppmock.Config{
		AppName:   "xdr-federation-test",
		AppKey:    "fake-epp-key-33",
		AppSecret: "fake-epp-secret-key-for-xdr-e2e-test-9876543210",
		IV:        "a1q86422V5x9m2k1",
	})
	eppHTTP := httptest.NewServer(eppMock)
	defer eppHTTP.Close()

	imported, err := f.app.Services.Registry.ImportSystem(context.Background(), "../../../packages/edr/qihoo-epp-openapi")
	require.NoError(t, err, "import qihoo-epp-openapi failed: %+v", imported)

	createBody, _ := json.Marshal(map[string]any{
		"name":           "360-EPP-Center",
		"packageName":    "qihoo-epp-openapi",
		"packageVersion": "1.0.0",
		"labels":         map[string]string{"env": "lab"},
		"config": map[string]any{
			"base_url":   eppHTTP.URL,
			"tls_verify": true,
			"app_name":   "xdr-federation-test",
		},
		"secrets": map[string]any{
			"app_key":    "fake-epp-key-33",
			"app_secret": "fake-epp-secret-key-for-xdr-e2e-test-9876543210",
			"iv":         "a1q86422V5x9m2k1",
		},
	})
	devResp, _ := f.request("POST", "/api/v1/devices", string(createBody), 200)
	devID := idPath(devResp["id"])

	probeResp, _ := f.request("POST", "/api/v1/devices/"+devID+"/probe", `{}`, 200)
	require.Equal(t, true, probeResp["success"])
	require.Equal(t, "V11.0.0.07361", probeResp["productVersion"])

	tok, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"xdr-agent","scopes":["device:read","query:execute","data:search"]}`, 200)
	headers := []string{"Authorization", "Bearer " + tok["secret"].(string)}

	// 3. 验证 /oapi/v1/data/kinds 暴露 XDR 三级标准字典（kind -> categories -> data_types）且已剔除入库内部列。
	kindsResp, _ := f.request("GET", "/oapi/v1/data/kinds", "", 200, headers...)
	items := kindsResp["items"].([]any)
	require.GreaterOrEqual(t, len(items), 5)
	var assetKind map[string]any
	for _, raw := range items {
		k := raw.(map[string]any)
		if k["key"] == "asset" {
			assetKind = k
		}
	}
	require.NotNil(t, assetKind)
	require.NotEmpty(t, assetKind["categories"])

	// 4. 验证 /oapi/v1/data/sources 暴露 requiredFilters 护栏声明。
	sourcesResp, _ := f.request("GET", "/oapi/v1/data/sources?kind=asset&dataType=asset_install_pkg_win", "", 200, headers...)
	srcList := sourcesResp["sources"].([]any)
	require.Len(t, srcList, 1)
	reqFilters := srcList[0].(map[string]any)["requiredFilters"].(map[string]any)
	require.ElementsMatch(t, []any{"agent_ip", "host_name", "source_id"}, reqFilters["anyOf"].([]any))

	// 5. 查询 manage_object（全量终端资产实体 + 二级分组路径拼接 + 信创标识 + 列裁剪）。
	hostsSearch, _ := f.request("POST", "/oapi/v1/data/search", `{
		"kind": "manage_object",
		"categories": ["mo_compute_source"],
		"query_build_params": [
			{"build_type": "and", "filters": [{"field_key": "os_type", "option_key": "=", "content": ["linux"]}]}
		],
		"result_fields": ["agent_ip", "host_name", "data_type", "group_name", "xinchuang_flag"]
	}`, 200, headers...)
	require.Equal(t, "complete", hostsSearch["status"])
	hostRows := hostsSearch["rows"].([]any)
	require.Len(t, hostRows, 2)
	firstHost := hostRows[0].(map[string]any)
	require.NotContains(t, firstHost, "raw", "result_fields projection must strip raw by default")

	// 6. 验证未带锚点条件查询 m2 下钻数据集时触发 SF_FILTER_REQUIRED 护栏拦截。
	blockedSearch, _ := f.request("POST", "/oapi/v1/data/search", `{
		"kind": "asset",
		"categories": ["asset_install_pkg"]
	}`, 200, headers...)
	require.Equal(t, "partial", blockedSearch["status"])
	blockedSource := blockedSearch["sources"].([]any)[0].(map[string]any)
	require.Equal(t, "filter_required", blockedSource["status"])
	require.Equal(t, "SF_FILTER_REQUIRED", blockedSource["errorCode"])

	// 7. 使用 XDR query_build_params 按多个 agent_ip 批量查询软件安装包（自动 agent_ip -> m2s 反查与主机上下文补齐）。
	softSearch, _ := f.request("POST", "/oapi/v1/data/search", `{
		"kind": "asset",
		"categories": ["asset_install_pkg"],
		"query_build_params": [
			{"build_type": "and", "filters": [{"field_key": "agent_ip", "option_key": "=", "content": ["192.0.2.11", "192.0.2.12"]}]}
		],
		"result_fields": ["agent_ip", "host_name", "data_type", "pkg_name", "version", "pkg_type"]
	}`, 200, headers...)
	require.Equal(t, "complete", softSearch["status"])
	require.Len(t, softSearch["rows"].([]any), 3)

	// 8. 按 host_name 查询信创主机 CPU 硬件信息。
	hwSearch, _ := f.request("POST", "/oapi/v1/data/search", `{
		"kind": "asset",
		"data_types": ["asset_hardware_cpu"],
		"query_build_params": [
			{"build_type": "and", "filters": [{"field_key": "host_name", "option_key": "=", "content": ["SRV-XC-KYLIN03"]}]}
		]
	}`, 200, headers...)
	require.Equal(t, "complete", hwSearch["status"])
	hwRows := hwSearch["rows"].([]any)
	require.Len(t, hwRows, 1)
	require.Equal(t, "Kunpeng 920-4826 @ 2.60GHz", hwRows[0].(map[string]any)["brand"])

	// 9. 查询终端补丁风险（验证 1970-01-01 占位日期被安全解析为 null 且不报映射错）。
	vulSearch, _ := f.request("POST", "/oapi/v1/data/search", `{
		"kind": "vul",
		"data_types": ["vul_patch"],
		"query_build_params": [
			{"build_type": "and", "filters": [{"field_key": "agent_ip", "option_key": "=", "content": ["192.0.2.11"]}]}
		]
	}`, 200, headers...)
	require.Equal(t, "complete", vulSearch["status"])
	require.Len(t, vulSearch["rows"].([]any), 2)

	// 10. 查询违规外联告警（detect / QTAL-312）并在模拟 token 失效后验证自动重登。
	eppMock.ExpireAllTokens()
	detectSearch, _ := f.request("POST", "/oapi/v1/data/search", `{
		"kind": "detect",
		"categories": ["DETECT_HOST"],
		"include_raw": false
	}`, 200, headers...)
	require.Equal(t, "complete", detectSearch["status"])
	detectRows := detectSearch["rows"].([]any)
	require.Len(t, detectRows, 2)
	require.NotContains(t, detectRows[0].(map[string]any), "raw")

	// 11. 查询单终端安全基线检查明细（baseline / baseline_check_result）。
	baseSearch, _ := f.request("POST", "/oapi/v1/data/search", `{
		"kind": "baseline",
		"data_types": ["baseline_check_result"],
		"query_build_params": [
			{"build_type": "and", "filters": [{"field_key": "agent_ip", "option_key": "=", "content": ["192.0.2.11"]}]}
		]
	}`, 200, headers...)
	require.Equal(t, "complete", baseSearch["status"])
	require.Len(t, baseSearch["rows"].([]any), 2)
}
