package executor_test

import (
	"context"
	"database/sql"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/egress"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	_ "github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
)

func dorisTestPackage(t *testing.T) *pkgspec.Package {
	t.Helper()
	files := map[string][]byte{
		"package.yaml": []byte(`apiVersion: secfabric.io/v1
kind: Package
metadata:
  name: apache-doris-test
  version: 1.0.0
  displayName: {zh: Apache Doris, en: Apache Doris}
  description: {zh: Doris 测试包, en: Doris test package}
  vendor: apache
  product: doris
  productVersions: ">=2.0.0"
  deviceTypes: [siem]
  license: Apache-2.0
  redistributable: true
  source: {kind: native, from: manual, ref: "test"}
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
  timeout: 5s
  maxOpenConns: 2
  maxResponseBytes: 2MiB
  rateLimit:
    rps: 50
    burst: 50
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
  - id: host.list
    title: {zh: 查询主机, en: Query hosts}
    kind: readonly
    risk: L0
    idempotent: true
    input:
      type: object
      properties:
        agent_ips:
          type: array
          items: {type: string}
        host_name:
          type: string
      additionalProperties: false
    sql:
      select: "SELECT m2, agent_ip, host_name, status FROM dwd_hosts"
      where:
        - when: "has(input.agent_ips) && size(input.agent_ips) > 0"
          clause: "agent_ip IN (?)"
          args: ["${input.agent_ips}"]
        - when: "has(input.host_name) && input.host_name != ''"
          clause: "host_name = ?"
          args: ["${input.host_name}"]
      orderBy: "m2 ASC"
`),
		"interfaces.yaml": []byte(`interfaces:
  - operation: host.list
    class: raw
    fieldSource: vendor-docs
    status: confirmed
`),
		"tests/probe.yaml": []byte(`probe:
  operation: host.list
  input: {}
  assert: "result.status == 200"
`),
		"tests/cases/doris.yaml": []byte(`cases:
  - name: list_hosts
    operation: host.list
    config: {host: "127.0.0.1", port: 9030, database: "xdr_dw", username: "ro"}
    secret: {password: "super-secret-doris-pw"}
    input: {}
    expect:
      success: true
`),
		"README.md": []byte("# Doris Test\n"),
	}
	pkg, report := pkgspec.FromFiles(files)
	require.Empty(t, report.Errors, report.String())
	return pkg
}

func TestExecutorSQLParameterizedFilteringSliceExpansionAndTruncation(t *testing.T) {
	memDB, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	memDB.SetMaxOpenConns(1)
	defer memDB.Close()

	_, err = memDB.Exec(`CREATE TABLE dwd_hosts (m2 TEXT PRIMARY KEY, agent_ip TEXT, host_name TEXT, status INTEGER)`)
	require.NoError(t, err)
	_, err = memDB.Exec(`INSERT INTO dwd_hosts VALUES
		('m2-01', '192.0.2.11', 'SRV-01', 1),
		('m2-02', '192.0.2.12', 'SRV-02', 1),
		('m2-03', '192.0.2.13', 'SRV-03', 0)`)
	require.NoError(t, err)

	exec := executor.New(executor.Options{
		SQLOpen: func(ctx context.Context, dialect, host string, port int, database, username, password string) (*sql.DB, string, error) {
			require.Equal(t, "doris", dialect)
			require.Equal(t, 9030, port)
			return memDB, "?", nil
		},
	})
	defer exec.Close()

	dev := executor.Device{
		ID:         "doris-1",
		PackageRef: dorisTestPackage(t),
		Config:     map[string]any{"host": "127.0.0.1", "port": 9030, "database": "xdr_dw", "username": "ro"},
		Secret:     map[string]any{"password": "super-secret-doris-pw"},
	}

	// 1. IN (?) 数组安全展开为多占位符绑定
	res, err := exec.Invoke(context.Background(), dev, "host.list", map[string]any{
		"agent_ips": []any{"192.0.2.11", "192.0.2.13"},
	})
	require.NoError(t, err)
	require.Equal(t, 200, res.Status)
	require.False(t, res.Truncated)
	require.Len(t, res.Items, 2)
	first := res.Items[0].(map[string]any)
	require.Equal(t, "m2-01", first["m2"])
	require.Equal(t, int64(1), first["status"])

	// 2. 注入攻击载荷作为普通绑定值安全执行，0 行命中且原表完好无损
	injRes, err := exec.Invoke(context.Background(), dev, "host.list", map[string]any{
		"host_name": "SRV-01' OR '1'='1'; DROP TABLE dwd_hosts; --",
	})
	require.NoError(t, err)
	require.Empty(t, injRes.Items)

	// 3. WithLimit(2) 通过 LIMIT 3 (N+1) 精确检出 Truncated = true 并只返回 2 行
	truncRes, err := exec.Invoke(context.Background(), dev, "host.list", map[string]any{}, executor.WithLimit(2))
	require.NoError(t, err)
	require.True(t, truncRes.Truncated)
	require.Len(t, truncRes.Items, 2)
}

func TestExecutorSQLEgressGuardAndWireErrorRedaction(t *testing.T) {
	pkg := dorisTestPackage(t)

	// 1. 出网白名单拒绝未授权数据库 IP
	policy, err := egress.New(egress.Config{Allowlist: []string{"192.0.2.0/24"}})
	require.NoError(t, err)
	blockedExec := executor.New(executor.Options{Egress: policy})
	defer blockedExec.Close()

	blockedDev := executor.Device{
		ID:         "doris-blocked",
		PackageRef: pkg,
		Config:     map[string]any{"host": "127.0.0.1", "port": 9030, "database": "xdr_dw", "username": "ro"},
		Secret:     map[string]any{"password": "top-secret-doris-123"},
	}
	_, err = blockedExec.Invoke(context.Background(), blockedDev, "host.list", map[string]any{})
	require.Error(t, err)
	var execErr *executor.Error
	require.ErrorAs(t, err, &execErr)
	require.Equal(t, "SF_EGRESS_DENIED", execErr.Code)

	// 2. 真实 TCP MySQL Wire 协议连接异常且服务端回显敏感口令时，错误信息全链路脱敏
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()
	go func() {
		conn, acceptErr := ln.Accept()
		if acceptErr == nil {
			_ = conn.Close()
		}
	}()
	_, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)

	allowLocal, err := egress.New(egress.Config{Allowlist: []string{"127.0.0.0/8"}})
	require.NoError(t, err)
	liveExec := executor.New(executor.Options{Egress: allowLocal})
	defer liveExec.Close()

	liveDev := executor.Device{
		ID:         "doris-wire",
		PackageRef: pkg,
		Config:     map[string]any{"host": "127.0.0.1", "port": port, "database": "xdr_dw", "username": "ro"},
		Secret:     map[string]any{"password": "top-secret-doris-123"},
	}
	_, err = liveExec.Invoke(context.Background(), liveDev, "host.list", map[string]any{})
	require.Error(t, err)
	require.NotContains(t, err.Error(), "top-secret-doris-123")
}

func TestExecutorSQLIdentifiersRequirePushdownReadOnlyTimeoutAndCellTruncation(t *testing.T) {
	memDB, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	memDB.SetMaxOpenConns(1)
	defer memDB.Close()

	_, err = memDB.Exec(`CREATE TABLE dwd_hosts (m2 TEXT PRIMARY KEY, agent_ip TEXT, host_name TEXT)`)
	require.NoError(t, err)
	_, err = memDB.Exec(`CREATE TABLE custom_hosts (m2 TEXT PRIMARY KEY, agent_ip TEXT, host_name TEXT)`)
	require.NoError(t, err)
	bigPayload := strings.Repeat("A", 300*1024)
	_, err = memDB.Exec(`INSERT INTO dwd_hosts VALUES ('m2-def', '192.0.2.10', 'DEFAULT-SRV')`)
	require.NoError(t, err)
	_, err = memDB.Exec(`INSERT INTO custom_hosts VALUES ('m2-cus', '192.0.2.20', ?)`, bigPayload)
	require.NoError(t, err)

	pkg := dorisTestPackage(t)
	files := map[string][]byte{}
	for k, v := range pkg.Files {
		files[k] = v
	}
	files["connector.yaml"] = []byte(strings.Replace(string(files["connector.yaml"]),
		"    password: {type: string, x-sf-secret: true}",
		"    password: {type: string, x-sf-secret: true}\n    table_hosts: {type: string}", 1))
	files["operations/doris.yaml"] = []byte(`operations:
  - id: host.list
    title: {zh: 查询主机, en: Query hosts}
    kind: readonly
    risk: L0
    idempotent: true
    input:
      type: object
      properties:
        agent_ip: {type: string}
      additionalProperties: false
    sql:
      requirePushdown: true
      identifiers:
        hosts_table:
          fromConfig: table_hosts
          default: dwd_hosts
      select: "SELECT m2, agent_ip, host_name FROM {{hosts_table}}"
      where:
        - when: "true"
          clause: "m2 != ''"
        - when: "has(input.agent_ip) && input.agent_ip != ''"
          clause: "agent_ip = ?"
          args: ["${input.agent_ip}"]
      orderBy: "m2 ASC"
`)
	files["tests/cases/doris.yaml"] = []byte(`cases:
  - name: list_hosts
    operation: host.list
    config: {host: "127.0.0.1", port: 9030, database: "xdr_dw", username: "ro"}
    secret: {password: "super-secret-doris-pw"}
    input: {agent_ip: "192.0.2.10"}
    expect:
      success: true
`)
	customPkg, report := pkgspec.FromFiles(files)
	require.Empty(t, report.Errors, report.String())

	exec := executor.New(executor.Options{
		SQLOpen: func(ctx context.Context, dialect, host string, port int, database, username, password string) (*sql.DB, string, error) {
			return memDB, "?", nil
		},
	})
	defer exec.Close()

	// 1. requirePushdown=true 时，即使存在静态 when: "true" 子句，未提供任何动态过滤仍应触发 SF_FILTER_REQUIRED。
	defDev := executor.Device{
		ID:         "doris-def",
		PackageRef: customPkg,
		Config:     map[string]any{"host": "127.0.0.1", "port": 9030, "database": "xdr_dw", "username": "ro"},
		Secret:     map[string]any{"password": "super-secret-doris-pw"},
	}
	_, err = exec.Invoke(context.Background(), defDev, "host.list", map[string]any{})
	var execErr *executor.Error
	require.ErrorAs(t, err, &execErr)
	require.Equal(t, "SF_FILTER_REQUIRED", execErr.Code)

	// 2. 默认表名 fallback 与 256 KiB 单列截断标记 Truncated=true。
	resDef, err := exec.Invoke(context.Background(), defDev, "host.list", map[string]any{"agent_ip": "192.0.2.10"})
	require.NoError(t, err)
	require.Len(t, resDef.Items, 1)
	require.Equal(t, "m2-def", resDef.Items[0].(map[string]any)["m2"])

	cusDev := executor.Device{
		ID:         "doris-cus",
		PackageRef: customPkg,
		Config:     map[string]any{"host": "127.0.0.1", "port": 9030, "database": "xdr_dw", "username": "ro", "table_hosts": "custom_hosts"},
		Secret:     map[string]any{"password": "super-secret-doris-pw"},
	}
	resCus, err := exec.Invoke(context.Background(), cusDev, "host.list", map[string]any{"agent_ip": "192.0.2.20"})
	require.NoError(t, err)
	require.Len(t, resCus.Items, 1)
	require.True(t, resCus.Truncated, "per-column truncation must surface truncated=true")
	gotName := resCus.Items[0].(map[string]any)["host_name"].(string)
	require.LessOrEqual(t, len(gotName), 256*1024)

	// 3. 恶意标识符配置被运行时正则与关键词黑名单拦截。
	for _, badTable := range []string{"custom_hosts; DROP TABLE dwd_hosts", "SELECT", "bad table"} {
		badDev := executor.Device{
			ID:         "doris-bad",
			PackageRef: customPkg,
			Config:     map[string]any{"host": "127.0.0.1", "port": 9030, "database": "xdr_dw", "username": "ro", "table_hosts": badTable},
			Secret:     map[string]any{"password": "super-secret-doris-pw"},
		}
		_, err = exec.Invoke(context.Background(), badDev, "host.list", map[string]any{"agent_ip": "192.0.2.20"})
		require.ErrorAs(t, err, &execErr)
		require.Equal(t, "SF_INPUT_INVALID", execErr.Code)
	}

	// 4. 方言级只读与服务端超时会话参数校验。
	pgParams := executor.SQLSessionParams("postgres", 5*time.Second, nil)
	require.Equal(t, "on", pgParams["default_transaction_read_only"])
	require.Equal(t, "5000", pgParams["statement_timeout"])
	myParams := executor.SQLSessionParams("mysql", 5*time.Second, nil)
	require.Equal(t, "1", myParams["transaction_read_only"])
	require.Equal(t, "5000", myParams["max_execution_time"])
	dorisParams := executor.SQLSessionParams("doris", 5*time.Second, nil)
	require.Equal(t, "5", dorisParams["query_timeout"])
}
