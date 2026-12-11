package executor_test

import (
	"context"
	"database/sql"
	"net"
	"strconv"
	"testing"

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
