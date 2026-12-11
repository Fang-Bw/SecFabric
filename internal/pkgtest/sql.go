package pkgtest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	_ "github.com/glebarez/sqlite"
)

// NewSQLSandbox 为 transport: sql 能力包提供纯内存、零网络的离线 SQLite 测试沙箱：
// 1. 执行用例声明的 schema DDL 与 seed 测试数据，真实演练 Executor 的 WHERE 裁剪、IN (?) 展开、参数绑定与 LIMIT N+1 截断；
// 2. 支持 queries 精确语句桩（自动兼容执行器追加的末尾 LIMIT ?），便于模拟 SELECT version() 等方言函数。
func NewSQLSandbox(spec *pkgspec.SQLMock, onQuery func()) (executor.SQLOpenFunc, executor.SQLQueryHook, func(), error) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, nil, func() {}, err
	}
	db.SetMaxOpenConns(1)
	cleanup := func() { _ = db.Close() }

	if spec != nil {
		for _, ddl := range spec.Schema {
			if _, execErr := db.Exec(ddl); execErr != nil {
				cleanup()
				return nil, nil, func() {}, fmt.Errorf("sqlMock schema failed: %w", execErr)
			}
		}
		for _, dml := range spec.Seed {
			if _, execErr := db.Exec(dml); execErr != nil {
				cleanup()
				return nil, nil, func() {}, fmt.Errorf("sqlMock seed failed: %w", execErr)
			}
		}
	}

	openFn := func(ctx context.Context, dialect, host string, port int, database, username, password string) (*sql.DB, string, error) {
		return db, "?", nil
	}

	hookFn := func(ctx context.Context, query string, args []any) ([]map[string]any, bool, error) {
		if onQuery != nil {
			onQuery()
		}
		if spec == nil || len(spec.Queries) == 0 {
			return nil, false, nil
		}
		normQuery := normalizeSQLWhitespace(query)
		trimmedLimit := strings.TrimSuffix(normQuery, " LIMIT ?")
		effectiveArgs := args
		if trimmedLimit != normQuery && len(args) > 0 {
			effectiveArgs = args[:len(args)-1]
		}
		for _, q := range spec.Queries {
			target := normalizeSQLWhitespace(q.Match)
			if !strings.EqualFold(normQuery, target) && !strings.EqualFold(trimmedLimit, target) {
				continue
			}
			if q.Args != nil && !sqlArgsMatch(q.Args, effectiveArgs) {
				continue
			}
			if q.Error != "" {
				return nil, true, errors.New(q.Error)
			}
			out := make([]map[string]any, len(q.Rows))
			for i, row := range q.Rows {
				copied := make(map[string]any, len(row))
				for k, v := range row {
					copied[k] = v
				}
				out[i] = copied
			}
			return out, true, nil
		}
		return nil, false, nil
	}

	return openFn, hookFn, cleanup, nil
}

func normalizeSQLWhitespace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func sqlArgsMatch(expected, actual []any) bool {
	if len(expected) != len(actual) {
		return false
	}
	for i := range expected {
		if fmt.Sprint(expected[i]) != fmt.Sprint(actual[i]) {
			return false
		}
	}
	return true
}
