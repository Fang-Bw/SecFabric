package pkgspec_test

import (
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func baseSQLPackageFiles() map[string][]byte {
	return map[string][]byte{
		"package.yaml": []byte(`apiVersion: secfabric.io/v1
kind: Package
metadata:
  name: apache-doris
  version: 1.0.0
  displayName: {zh: Apache Doris 数仓, en: Apache Doris}
  description: {zh: Apache Doris 外部数据库实时查询包, en: Apache Doris SQL query package}
  vendor: apache
  product: doris
  productVersions: ">=2.0.0"
  deviceTypes: [siem]
  license: Apache-2.0
  redistributable: true
  source: {kind: native, from: manual, ref: "vendor-docs:apache-doris-mysql-protocol"}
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
  timeout: 15s
  maxOpenConns: 4
  maxResponseBytes: 8MiB
  rateLimit:
    rps: 10
    burst: 20
credentials:
  type: object
  properties:
    host: {type: string, minLength: 1}
    port: {type: integer, default: 9030, minimum: 1, maximum: 65535}
    database: {type: string, minLength: 1}
    username: {type: string, minLength: 1}
    password: {type: string, minLength: 1, x-sf-secret: true}
  required: [host, database, username, password]
  additionalProperties: false
`),
		"operations/doris.yaml": []byte(`operations:
  - id: system.version.query
    title: {zh: 查询 Doris 版本, en: Query Doris version}
    kind: readonly
    risk: L0
    idempotent: true
    input:
      type: object
      additionalProperties: false
    sql:
      select: "SELECT version() AS version"
  - id: host.inventory.query
    title: {zh: 查询主机资产表, en: Query host inventory}
    kind: readonly
    risk: L0
    idempotent: true
    input:
      type: object
      properties:
        agent_ips:
          type: array
          items: {type: string}
        os_type:
          type: string
      additionalProperties: false
    sql:
      select: "SELECT m2, agent_ip, host_name, os_type, update_time FROM dwd_host_latest"
      where:
        - when: "has(input.agent_ips) && size(input.agent_ips) > 0"
          clause: "agent_ip IN (?)"
          args: ["${input.agent_ips}"]
        - when: "has(input.os_type) && input.os_type != ''"
          clause: "os_type = ?"
          args: ["${input.os_type}"]
      orderBy: "update_time DESC"
`),
		"interfaces.yaml": []byte(`interfaces:
  - operation: system.version.query
    class: raw
    fieldSource: vendor-docs
    status: confirmed
  - operation: host.inventory.query
    class: raw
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
  - name: probe_version
    operation: system.version.query
    probe: true
    config: {host: "127.0.0.1", port: 9030, database: "sec_dw", username: "readonly"}
    secret: {password: "fake-doris-pass"}
    input: {}
    sqlMock:
      queries:
        - match: "SELECT version() AS version"
          rows:
            - version: "5.7.99-Doris-2.1.7"
    expect:
      success: true
      assert: "result.items[0].version == '5.7.99-Doris-2.1.7'"
`),
		"README.md": []byte("# Apache Doris\n"),
	}
}

func TestLoadValidDorisSQLPackage(t *testing.T) {
	pkg, report := pkgspec.FromFiles(baseSQLPackageFiles())
	require.Empty(t, report.Errors, report.String())
	require.Equal(t, "sql", pkg.Connector.Transport)
	require.Equal(t, "doris", pkg.Connector.SQL.Dialect)
	require.Equal(t, "sql", pkg.Connector.AuthLabel())
	op, ok := pkg.Operation("host.inventory.query")
	require.True(t, ok)
	require.NotNil(t, op.SQL)
	require.Len(t, op.SQL.Where, 2)
}

func TestSQLValidationRejectsInjectionMultiStatementWriteAndArityMismatch(t *testing.T) {
	t.Run("rejects CEL interpolation inside SQL template string", func(t *testing.T) {
		files := baseSQLPackageFiles()
		files["operations/doris.yaml"] = []byte(`operations:
  - id: system.version.query
    kind: readonly
    input: {type: object}
    sql:
      select: "SELECT * FROM hosts WHERE ip = '${input.ip}'"
`)
		_, report := pkgspec.FromFiles(files)
		require.NotEmpty(t, report.Errors)
		require.Contains(t, report.String(), "SQL templates must not contain")
	})

	t.Run("rejects multi-statement semicolon and dangerous keywords in readonly SQL", func(t *testing.T) {
		files := baseSQLPackageFiles()
		files["operations/doris.yaml"] = []byte(`operations:
  - id: system.version.query
    kind: readonly
    input: {type: object}
    sql:
      select: "SELECT 1; DROP TABLE hosts"
`)
		_, report := pkgspec.FromFiles(files)
		require.NotEmpty(t, report.Errors)
	})

	t.Run("rejects INTO OUTFILE in readonly SQL", func(t *testing.T) {
		files := baseSQLPackageFiles()
		files["operations/doris.yaml"] = []byte(`operations:
  - id: system.version.query
    kind: readonly
    input: {type: object}
    sql:
      select: "SELECT * FROM hosts INTO OUTFILE '/tmp/dump'"
`)
		_, report := pkgspec.FromFiles(files)
		require.NotEmpty(t, report.Errors)
	})

	t.Run("rejects placeholder arity mismatch", func(t *testing.T) {
		files := baseSQLPackageFiles()
		files["operations/doris.yaml"] = []byte(`operations:
  - id: system.version.query
    kind: readonly
    input: {type: object, properties: {a: {type: string}}}
    sql:
      select: "SELECT 1 FROM hosts"
      where:
        - clause: "a = ? AND b = ?"
          args: ["${input.a}"]
`)
		_, report := pkgspec.FromFiles(files)
		require.NotEmpty(t, report.Errors)
		require.Contains(t, report.String(), "placeholder")
	})

	t.Run("rejects mixing http request operation inside sql transport package", func(t *testing.T) {
		files := baseSQLPackageFiles()
		files["operations/doris.yaml"] = []byte(`operations:
  - id: system.version.query
    kind: readonly
    input: {type: object}
    request:
      method: GET
      path: /version
`)
		_, report := pkgspec.FromFiles(files)
		require.NotEmpty(t, report.Errors)
	})
}
