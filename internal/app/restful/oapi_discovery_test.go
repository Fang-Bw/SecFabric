package restful

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func discoveryTestPackageFiles() map[string][]byte {
	return map[string][]byte{
		"package.yaml": []byte(`{
  "apiVersion": "secfabric.io/v1",
  "kind": "Package",
  "metadata": {
    "name": "demo-discovery",
    "version": "1.0.0",
    "displayName": {"zh": "自发现示例", "en": "Discovery Demo"},
    "description": {"zh": "测试自发现接口", "en": "Discovery test package"},
    "vendor": "demo",
    "product": "discovery",
    "productVersions": "1.0",
    "deviceTypes": ["vuln"],
    "license": "Apache-2.0",
    "redistributable": true,
    "source": {"kind": "native", "from": "manual"},
    "maintainers": [{"name": "secfabric"}]
  },
  "spec": {"engine": ">=0.1.0"}
}`),
		"connector.yaml": []byte(`{
  "transport": "http",
  "http": {"baseURL": "${config.base_url}"},
  "credentials": {
    "type": "object",
    "properties": {
      "base_url": {"type": "string", "format": "uri"},
      "api_key": {"type": "string", "x-sf-secret": true}
    },
    "required": ["base_url", "api_key"]
  },
  "auth": {
    "type": "apikey",
    "apikey": {"in": "header", "name": "X-API-Key", "value": "${secret.api_key}"}
  }
}`),
		"operations/ops.yaml": []byte(`{
  "operations": [
    {
      "id": "vulns.list",
      "title": {"zh": "漏洞列表", "en": "List vulnerabilities"},
      "kind": "readonly",
      "risk": "L0",
      "idempotent": true,
      "tags": ["vuln"],
      "input": {
        "type": "object",
        "properties": {
          "ip": {"type": "string"}
        },
        "additionalProperties": false
      },
      "request": {"method": "GET", "path": "/api/vulns", "query": {"ip": "${default(input.ip, '')}"}},
      "pagination": {"type": "page", "pageParam": "page", "limitParam": "size", "pageSize": 50, "maxPages": 5},
      "response": {"data": "resp.body", "items": "resp.body.items", "total": "resp.body.total"}
    },
    {
      "id": "tasks.list",
      "title": {"zh": "历史扫描任务", "en": "List scan tasks"},
      "kind": "readonly",
      "risk": "L0",
      "idempotent": true,
      "tags": ["task"],
      "input": {
        "type": "object",
        "properties": {
          "start_time": {"type": "string"},
          "end_time": {"type": "string"}
        },
        "additionalProperties": false
      },
      "request": {"method": "GET", "path": "/api/tasks"},
      "response": {"data": "resp.body", "items": "resp.body.items"}
    },
    {
      "id": "secrets.export",
      "title": {"zh": "导出密钥", "en": "Export secrets"},
      "kind": "readonly",
      "risk": "L0",
      "input": {"type": "object", "additionalProperties": false},
      "request": {"method": "GET", "path": "/api/secrets"},
      "response": {"data": "resp.body"}
    },
    {
      "id": "tasks.delete",
      "title": {"zh": "删除任务", "en": "Delete task"},
      "kind": "mutation",
      "risk": "L2",
      "input": {
        "type": "object",
        "properties": {"task_id": {"type": "string"}},
        "required": ["task_id"],
        "additionalProperties": false
      },
      "request": {"method": "DELETE", "path": "/api/tasks/${input.task_id}"},
      "response": {"data": "resp.body"}
    }
  ]
}`),
		"datasets.yaml": []byte(`{
  "datasets": [
    {
      "id": "demo-vulns",
      "kind": "vulnerability",
      "data_types": [],
      "operation": "vulns.list",
      "fieldSource": "vendor-docs",
      "time": {"field": "event_time"},
      "pushdown": {
        "host_ip": {"ops": ["eq", "in"], "input": {"ip": "${q.op == 'in' ? q.value.join(',') : q.value}"}}
      },
      "limits": {"maxRows": 2000},
      "map": {
        "event_time": "now",
        "data_type": "''",
        "host_ip": "r.ip",
        "cve_id": "r.cve",
        "vuln_name": "r.name"
      }
    }
  ]
}`),
		"capabilities.yaml": []byte(`{
  "bindings": [
    {
      "capability": "device.health",
      "fieldSource": "vendor-docs",
      "steps": [{"id": "check", "operation": "tasks.list", "input": {}}],
      "output": {"status": "healthy", "version": "1.0", "raw": "${steps.check.data}"}
    }
  ]
}`),
		"interfaces.yaml": []byte(`{
  "interfaces": [
    {"operation": "vulns.list", "class": "dataset", "target": "demo-vulns", "fieldSource": "vendor-docs", "status": "confirmed"},
    {"operation": "tasks.list", "class": "raw", "fieldSource": "vendor-docs", "status": "confirmed", "note": "Query scan tasks by time window"},
    {"operation": "secrets.export", "class": "hidden", "fieldSource": "vendor-docs", "status": "confirmed"}
  ]
}`),
		"tests/probe.yaml": []byte(`{"probe": {"operation": "tasks.list", "input": {}, "assert": "result.status == 200"}}`),
		"tests/cases/discovery.yaml": []byte(`{
  "cases": [
    {
      "name": "dataset-vulns",
      "now": "2026-01-01T00:00:00Z",
      "dataset": "demo-vulns",
      "config": {"base_url": "http://mock"},
      "secret": {"api_key": "fake-secret-value"},
      "input": {},
      "mock": [
        {
          "match": {"method": "GET", "path": "/api/vulns"},
          "respond": {"status": 200, "body": {"items": [{"ip": "192.0.2.10", "cve": "CVE-2025-0001", "name": "Demo Vuln"}], "total": 1}}
        }
      ],
      "expect": {
        "success": true,
        "rows": [
          {"event_time": "2026-01-01T00:00:00Z", "data_type": "", "host_ip": "192.0.2.10", "cve_id": "CVE-2025-0001", "vuln_name": "Demo Vuln"}
        ]
      }
    },
    {
      "name": "mutation-delete-task",
      "operation": "tasks.delete",
      "config": {"base_url": "http://mock"},
      "secret": {"api_key": "fake-secret-value"},
      "input": {"task_id": "task-1"},
      "mock": [
        {
          "match": {"method": "DELETE", "path": "/api/tasks/task-1"},
          "respond": {"status": 200, "body": {"deleted": true}}
        }
      ],
      "expect": {
        "success": true,
        "assert": "result.status == 200"
      }
    }
  ]
}`),
		"README.md": []byte("# Discovery Demo\n"),
	}
}

func TestOAPIDiscoveryEndpointsAndSecurityBoundaries(t *testing.T) {
	t.Setenv("SF_MASTER_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)))
	f := newFixture(t)
	f.loginAndChange()
	res, err := f.app.Services.Registry.ImportSystemFiles(context.Background(), discoveryTestPackageFiles())
	require.NoError(t, err, "validation errors: %+v", res.Validation.Errors)

	d1, _ := f.request("POST", "/api/v1/devices", `{"name":"RSAS Prod","packageName":"demo-discovery","packageVersion":"1.0.0","labels":{"zone":"prod"},"config":{"base_url":"https://scanner.example.invalid"},"secrets":{"api_key":"super-secret-do-not-leak"}}`, 200)
	d2, _ := f.request("POST", "/api/v1/devices", `{"name":"RSAS Other","packageName":"demo-discovery","packageVersion":"1.0.0","labels":{"zone":"other"},"config":{"base_url":"https://other.example.invalid"},"secrets":{"api_key":"other-secret-do-not-leak"}}`, 200)
	d1ID := idPath(d1["id"])
	d2ID := idPath(d2["id"])

	// Scoped readonly token limited to zone=prod.
	tok, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"agent-discovery","scopes":["device:read","query:execute","data:search"],"selector":{"labels":{"zone":["prod"]}}}`, 200)
	headers := []string{"Authorization", "Bearer " + tok["secret"].(string)}

	// 1. OpenAPI 3.1 includes all three new discovery endpoints.
	doc, _ := f.request("GET", "/oapi/v1/openapi.json", "", 200)
	paths := doc["paths"].(map[string]any)
	require.Contains(t, paths, "/oapi/v1/devices/{id}")
	require.Contains(t, paths, "/oapi/v1/devices/{id}/operations")
	require.Contains(t, paths, "/oapi/v1/data/sources")

	// 2. GET /oapi/v1/devices/:id returns support summary and never leaks config or secrets.
	detail, _ := f.request("GET", "/oapi/v1/devices/"+d1ID, "", 200, headers...)
	require.Equal(t, "RSAS Prod", detail["name"])
	require.NotContains(t, detail, "config")
	require.NotContains(t, detail, "secrets")
	rawDetail, _ := json.Marshal(detail)
	require.NotContains(t, string(rawDetail), "super-secret-do-not-leak")
	require.NotContains(t, string(rawDetail), "scanner.example.invalid")
	support := detail["support"].(map[string]any)
	datasets := support["datasets"].([]any)
	require.Len(t, datasets, 1)
	ds0 := datasets[0].(map[string]any)
	require.Equal(t, "demo-vulns", ds0["id"])
	require.Equal(t, false, ds0["timePushdown"])
	require.Contains(t, ds0["pushdown"].(map[string]any), "host_ip")
	// Out-of-scope device must return 404.
	f.request("GET", "/oapi/v1/devices/"+d2ID, "", 404, headers...)

	// 3. GET /oapi/v1/devices/:id/operations returns only non-hidden readonly ops.
	ops, _ := f.request("GET", "/oapi/v1/devices/"+d1ID+"/operations", "", 200, headers...)
	require.EqualValues(t, 2, ops["total"])
	rawOps, _ := json.Marshal(ops)
	require.NotContains(t, string(rawOps), "secrets.export")
	require.NotContains(t, string(rawOps), "tasks.delete")
	require.NotContains(t, string(rawOps), "super-secret-do-not-leak")
	require.NotContains(t, string(rawOps), "/api/tasks")
	// Progressive disclosure: class=raw + includeSchema=false omits input schema.
	rawOnly, _ := f.request("GET", "/oapi/v1/devices/"+d1ID+"/operations?class=raw&includeSchema=false", "", 200, headers...)
	require.EqualValues(t, 1, rawOnly["total"])
	taskItem := rawOnly["items"].([]any)[0].(map[string]any)
	require.Equal(t, "tasks.list", taskItem["id"])
	require.Equal(t, "raw", taskItem["class"])
	require.NotContains(t, taskItem, "input")
	// Single op lookup with schema includes input properties.
	singleOp, _ := f.request("GET", "/oapi/v1/devices/"+d1ID+"/operations?op=tasks.list", "", 200, headers...)
	require.EqualValues(t, 1, singleOp["total"])
	taskWithSchema := singleOp["items"].([]any)[0].(map[string]any)
	props := taskWithSchema["input"].(map[string]any)["properties"].(map[string]any)
	require.Contains(t, props, "start_time")
	require.Contains(t, props, "end_time")
	// Out-of-scope device operations return 404.
	f.request("GET", "/oapi/v1/devices/"+d2ID+"/operations", "", 404, headers...)

	// 4. GET /oapi/v1/data/sources exposes pushdown and respects token scope.
	srcs, _ := f.request("GET", "/oapi/v1/data/sources?kind=vulnerability", "", 200, headers...)
	require.EqualValues(t, 1, srcs["total"])
	require.Equal(t, "vulnerability", srcs["kind"])
	commonPush := srcs["commonPushdown"].(map[string]any)
	require.Equal(t, []any{"eq", "in"}, commonPush["host_ip"])
	src0 := srcs["sources"].([]any)[0].(map[string]any)
	require.Equal(t, d1["id"], src0["deviceId"])
	require.Equal(t, "demo-vulns", src0["datasetId"])

	// 5. GET /oapi/v1/capabilities includes deviceIds alongside devices.
	caps, _ := f.request("GET", "/oapi/v1/capabilities?keyword=device.health", "", 200, headers...)
	capItem := caps["items"].([]any)[0].(map[string]any)
	require.Equal(t, []any{d1["id"]}, capItem["deviceIds"])

	// 6. RBAC isolation: token with only device:read cannot call operations or data/sources.
	narrowTok, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"only-device-read","scopes":["device:read"],"selector":{"labels":{"zone":["prod"]}}}`, 200)
	narrowHeaders := []string{"Authorization", "Bearer " + narrowTok["secret"].(string)}
	f.request("GET", "/oapi/v1/devices/"+d1ID, "", 200, narrowHeaders...)
	f.request("GET", "/oapi/v1/devices/"+d1ID+"/operations", "", 403, narrowHeaders...)
	f.request("GET", "/oapi/v1/data/sources?kind=vulnerability", "", 403, narrowHeaders...)
}
