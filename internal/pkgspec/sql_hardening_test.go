package pkgspec_test

import (
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestSQLIdentifiersAndRequirePushdownValidation(t *testing.T) {
	t.Run("accepts declared identifier mapping and requirePushdown", func(t *testing.T) {
		files := baseSQLPackageFiles()
		files["connector.yaml"] = []byte(strings.Replace(string(files["connector.yaml"]),
			"    password: {type: string, minLength: 1, x-sf-secret: true}",
			"    password: {type: string, minLength: 1, x-sf-secret: true}\n    table_hosts: {type: string}", 1))
		files["operations/doris.yaml"] = []byte(`operations:
  - id: system.version.query
    title: {zh: 查询 Doris 版本, en: Query Doris version}
    kind: readonly
    risk: L0
    idempotent: true
    input: {type: object, additionalProperties: false}
    sql:
      select: "SELECT version() AS version"
  - id: host.inventory.query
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
      select: "SELECT m2, agent_ip FROM {{hosts_table}}"
      where:
        - when: "has(input.agent_ip) && input.agent_ip != ''"
          clause: "agent_ip = ?"
          args: ["${input.agent_ip}"]
      orderBy: "m2 ASC"
`)
		pkg, report := pkgspec.FromFiles(files)
		require.Empty(t, report.Errors, report.String())
		require.True(t, pkg.Operations[1].SQL.RequirePushdown)
		require.Equal(t, "dwd_hosts", pkg.Operations[1].SQL.Identifiers["hosts_table"].Default)
	})

	t.Run("rejects undeclared identifier placeholder", func(t *testing.T) {
		files := baseSQLPackageFiles()
		files["operations/doris.yaml"] = []byte(`operations:
  - id: host.list
    title: {zh: 查询主机, en: Query hosts}
    kind: readonly
    risk: L0
    idempotent: true
    input: {type: object, properties: {}, additionalProperties: false}
    sql:
      select: "SELECT m2 FROM {{undeclared_table}}"
`)
		_, report := pkgspec.FromFiles(files)
		require.NotEmpty(t, report.Errors)
	})

	t.Run("rejects unsafe identifier defaults and SQL keyword defaults", func(t *testing.T) {
		for _, badDefault := range []string{"dwd_hosts; DROP TABLE x", "select", "bad table", "`quoted`"} {
			files := baseSQLPackageFiles()
			files["operations/doris.yaml"] = []byte(`operations:
  - id: host.list
    title: {zh: 查询主机, en: Query hosts}
    kind: readonly
    risk: L0
    idempotent: true
    input: {type: object, properties: {}, additionalProperties: false}
    sql:
      identifiers:
        tbl:
          default: "` + badDefault + `"
      select: "SELECT m2 FROM {{tbl}}"
`)
			_, report := pkgspec.FromFiles(files)
			require.NotEmpty(t, report.Errors, "default %q must fail", badDefault)
		}
	})

	t.Run("rejects fromConfig pointing to secret or missing credential field", func(t *testing.T) {
		for _, cfgKey := range []string{"password", "nonexistent_field"} {
			files := baseSQLPackageFiles()
			files["operations/doris.yaml"] = []byte(`operations:
  - id: host.list
    title: {zh: 查询主机, en: Query hosts}
    kind: readonly
    risk: L0
    idempotent: true
    input: {type: object, properties: {}, additionalProperties: false}
    sql:
      identifiers:
        tbl:
          fromConfig: ` + cfgKey + `
          default: dwd_hosts
      select: "SELECT m2 FROM {{tbl}}"
`)
			_, report := pkgspec.FromFiles(files)
			require.NotEmpty(t, report.Errors, "fromConfig %q must fail", cfgKey)
		}
	})
}
