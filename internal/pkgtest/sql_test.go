package pkgtest_test

import (
	"context"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func TestRunOfflineSQLPackageWithDatasetsAndPushdown(t *testing.T) {
	files := map[string][]byte{
		"package.yaml": []byte(`apiVersion: secfabric.io/v1
kind: Package
metadata:
  name: apache-doris
  version: 1.0.0
  displayName: {zh: Apache Doris, en: Apache Doris}
  description: {zh: Doris SQL 包, en: Doris SQL package}
  vendor: apache
  product: doris
  productVersions: ">=2.0.0"
  deviceTypes: [siem]
  license: Apache-2.0
  redistributable: true
  source: {kind: native, from: manual, ref: "vendor-docs:apache-doris"}
  maintainers: [{name: secfabric}]
spec:
  engine: ">=1.0.0"
`),
		"connector.yaml": []byte(`transport: sql
sql:
  dialect: doris
  host: "${config.host}"
  port: "${config.port}"
  database: "${config.database}"
  username: "${config.username}"
  password: "${secret.password}"
  readOnly: true
  timeout: 10s
credentials:
  type: object
  properties:
    host: {type: string}
    port: {type: integer, default: 9030}
    database: {type: string}
    username: {type: string}
    password: {type: string, x-sf-secret: true}
  required: [host, database, username, password]
  additionalProperties: false
`),
		"operations/doris.yaml": []byte(`operations:
  - id: system.version.query
    title: {zh: 版本探针, en: Probe version}
    kind: readonly
    risk: L0
    idempotent: true
    input: {type: object, additionalProperties: false}
    sql:
      select: "SELECT version() AS version"
  - id: hosts.query
    title: {zh: 查询主机表, en: Query hosts table}
    kind: readonly
    risk: L0
    idempotent: true
    input:
      type: object
      properties:
        agent_ips:
          type: array
          items: {type: string}
      additionalProperties: false
    sql:
      select: "SELECT m2, agent_ip, host_name, os_type, status, update_time FROM dwd_hosts"
      where:
        - when: "has(input.agent_ips) && size(input.agent_ips) > 0"
          clause: "agent_ip IN (?)"
          args: ["${input.agent_ips}"]
      orderBy: "m2 ASC"
`),
		"datasets.yaml": []byte(`datasets:
  - id: doris-hosts
    kind: manage_object
    data_types:
      - manage_object_host
    operation: hosts.query
    fieldSource: vendor-docs
    time:
      field: process_time
    pushdown:
      agent_ip:
        ops: [eq, in]
        input:
          agent_ips: "${q.op == 'in' ? q.value : [q.value]}"
    limits:
      maxRows: 5000
    map:
      process_time: "now"
      data_type: "'manage_object_host'"
      source_id: "string(r.m2)"
      agent_ip: "string(r.agent_ip)"
      host_name: "string(r.host_name)"
      os_type: "string(r.os_type)"
      host_connection_status: "int(r.status) == 1 ? 'connected' : 'disconnected'"
`),
		"interfaces.yaml": []byte(`interfaces:
  - operation: system.version.query
    class: raw
    fieldSource: vendor-docs
    status: confirmed
  - operation: hosts.query
    class: dataset
    target: doris-hosts
    fieldSource: vendor-docs
    status: confirmed
`),
		"tests/probe.yaml": []byte(`probe:
  operation: system.version.query
  input: {}
  assert: "result.items.size() == 1"
  versionExpr: "string(result.items[0].version)"
`),
		"tests/cases/doris.yaml": []byte(`cases:
  - name: probe_doris_version
    operation: system.version.query
    probe: true
    config: {host: "127.0.0.1", port: 9030, database: "xdr_dw", username: "ro"}
    secret: {password: "fake-pw"}
    input: {}
    sqlMock:
      queries:
        - match: "SELECT version() AS version"
          rows:
            - version: "5.7.99-Doris-2.1.7"
    expect:
      success: true
      assert: "result.items[0].version == '5.7.99-Doris-2.1.7'"
  - name: query_doris_hosts_dataset_with_pushdown
    now: "2026-10-12T10:00:00Z"
    dataset: doris-hosts
    filter:
      field: agent_ip
      op: eq
      value: "192.0.2.21"
    config: {host: "127.0.0.1", port: 9030, database: "xdr_dw", username: "ro"}
    secret: {password: "fake-pw"}
    sqlMock:
      schema:
        - "CREATE TABLE dwd_hosts (m2 TEXT PRIMARY KEY, agent_ip TEXT, host_name TEXT, os_type TEXT, status INTEGER, update_time TEXT)"
      seed:
        - "INSERT INTO dwd_hosts VALUES ('m2-d1', '192.0.2.21', 'DORIS-SRV-01', 'linux', 1, '2026-10-12 09:00:00'), ('m2-d2', '192.0.2.22', 'DORIS-SRV-02', 'windows', 0, '2026-10-12 08:00:00')"
    expect:
      success: true
      input:
        agent_ips: ["192.0.2.21"]
      rows:
        - process_time: "2026-10-12T10:00:00Z"
          data_type: "manage_object_host"
          source_id: "m2-d1"
          agent_ip: "192.0.2.21"
          host_name: "DORIS-SRV-01"
          os_type: "linux"
          host_connection_status: "connected"
`),
		"README.md": []byte("# Doris\n"),
	}

	pkg, validation := pkgspec.FromFiles(files)
	require.Empty(t, validation.Errors, validation.String())

	report := pkgtest.Run(context.Background(), pkg, "")
	require.True(t, report.Success, "%+v", report.Cases)
	require.Len(t, report.Cases, 2)
}
