package pkgspec

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/JimWen/secfabric/internal/expr"
)

var (
	sqlSelectPrefix    = regexp.MustCompile(`(?is)^\s*SELECT\b`)
	sqlForbiddenTokens = regexp.MustCompile(`(?i)\b(INTO\s+OUTFILE|INTO\s+DUMPFILE|FOR\s+UPDATE|LOCK\s+IN\s+SHARE\s+MODE|INSERT|UPDATE|DELETE|REPLACE|DROP|ALTER|TRUNCATE|CREATE|GRANT|REVOKE|LOAD\s+DATA|CALL|EXEC|EXECUTE|SET|SHOW\s+GRANTS)\b`)
	sqlLimitClause     = regexp.MustCompile(`(?i)\bLIMIT\b`)
)

// ValidateSQLTemplate 执行编译期与运行期双重静态 SQL 模板安全校验：
// 1. 严禁在 SQL 文本中直接写 ${...} 动态插值（所有动态值必须经 args 走驱动层 ? 参数绑定，从根源阻断 SQL 注入）；
// 2. 严禁分号多语句与 SQL 注释符（-- / /* */）；
// 3. 只读查询仅允许单条 SELECT，拒绝 INTO OUTFILE、锁表及 DDL/DML/DCL 关键字，且禁止硬编码 LIMIT（由执行器统一注入有界 LIMIT N+1）；
// 4. 静态校验未加引号的 ? 占位符数量与 args 数组长度严格一致。
func ValidateSQLTemplate(q SQLQuery) error {
	if err := checkSQLFragment("select", q.Select, len(q.Args), true); err != nil {
		return err
	}
	if !sqlSelectPrefix.MatchString(q.Select) {
		return fmt.Errorf("readonly SQL select must begin with SELECT")
	}
	for i, w := range q.Where {
		if err := checkSQLFragment(fmt.Sprintf("where[%d].clause", i), w.Clause, len(w.Args), true); err != nil {
			return err
		}
	}
	if q.GroupBy != "" {
		if err := checkSQLFragment("groupBy", q.GroupBy, 0, false); err != nil {
			return err
		}
	}
	if q.OrderBy != "" {
		if err := checkSQLFragment("orderBy", q.OrderBy, 0, false); err != nil {
			return err
		}
	}
	return nil
}

func checkSQLFragment(name, fragment string, expectedArgs int, allowPlaceholders bool) error {
	trimmed := strings.TrimSpace(fragment)
	if trimmed == "" {
		return fmt.Errorf("%s must not be empty", name)
	}
	if strings.Contains(fragment, "${") {
		return fmt.Errorf("%s: SQL templates must not contain CEL interpolation; bind dynamic values via args", name)
	}
	if strings.ContainsRune(fragment, 0) || strings.Contains(fragment, ";") || strings.Contains(fragment, "--") || strings.Contains(fragment, "/*") || strings.Contains(fragment, "*/") {
		return fmt.Errorf("%s: SQL templates must not contain semicolons, null bytes, or SQL comments", name)
	}
	stripped, placeholders, err := stripLiteralsAndCountPlaceholders(fragment)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if sqlForbiddenTokens.MatchString(stripped) {
		return fmt.Errorf("%s: forbidden SQL keyword in readonly query", name)
	}
	if sqlLimitClause.MatchString(stripped) {
		return fmt.Errorf("%s: omit explicit LIMIT in SQL templates; executor applies bounded LIMIT automatically", name)
	}
	if !allowPlaceholders && placeholders > 0 {
		return fmt.Errorf("%s: placeholders are not allowed in %s", name, name)
	}
	if placeholders != expectedArgs {
		return fmt.Errorf("%s: placeholder count (%d) does not match args length (%d)", name, placeholders, expectedArgs)
	}
	return nil
}

// stripLiteralsAndCountPlaceholders 剥离单引号/双引号字面量内容并统计真实 ? 占位符数量，同时拒绝未闭合引号。
func stripLiteralsAndCountPlaceholders(sql string) (string, int, error) {
	var out strings.Builder
	out.Grow(len(sql))
	placeholders := 0
	var quote rune
	for i := 0; i < len(sql); i++ {
		ch := rune(sql[i])
		if quote != 0 {
			if ch == '\\' && i+1 < len(sql) {
				i++
				continue
			}
			if ch == quote {
				if i+1 < len(sql) && rune(sql[i+1]) == quote {
					i++
					continue
				}
				quote = 0
			}
			continue
		}
		if ch == '\'' || ch == '"' {
			quote = ch
			out.WriteByte(' ')
			continue
		}
		if ch == '?' {
			placeholders++
		}
		out.WriteByte(sql[i])
	}
	if quote != 0 {
		return "", 0, fmt.Errorf("unterminated string literal in SQL template")
	}
	return out.String(), placeholders, nil
}

func (v *validator) sqlConnector(c Connector) {
	file := "connector.yaml"
	v.value(file, "sql.host", c.SQL.Host, expr.Authentication, false)
	if c.SQL.Port != nil {
		v.value(file, "sql.port", c.SQL.Port, expr.Authentication, false)
	}
	v.value(file, "sql.database", c.SQL.Database, expr.Authentication, false)
	v.value(file, "sql.username", c.SQL.Username, expr.Authentication, false)
	if c.SQL.Password != "" {
		v.value(file, "sql.password", c.SQL.Password, expr.Authentication, false)
	}
	if c.SQL.TLSMode != nil {
		v.value(file, "sql.tlsMode", c.SQL.TLSMode, expr.Authentication, false)
	}
	v.duration(file, "sql.timeout", c.SQL.Timeout)
	if _, err := ResponseLimit(c.SQL.MaxResponseBytes); err != nil {
		v.issue(file, "sql.maxResponseBytes", "limit", err.Error())
	}
}

func (v *validator) sqlOperation(o *Operation, path string) {
	if o.Kind != "readonly" {
		v.issue(o.File, path+".kind", "readonly", "sql transport operations must be readonly")
	}
	if o.SQL == nil {
		v.issue(o.File, path+".sql", "required", "sql transport operations require sql or compose")
		return
	}
	if err := ValidateSQLTemplate(*o.SQL); err != nil {
		v.issue(o.File, path+".sql", "sql", err.Error())
	}
	for i, arg := range o.SQL.Args {
		v.value(o.File, fmt.Sprintf("%s.sql.args[%d]", path, i), arg, expr.Request, false)
	}
	for i, w := range o.SQL.Where {
		wPath := fmt.Sprintf("%s.sql.where[%d]", path, i)
		v.expression(o.File, wPath+".when", w.When, expr.Request)
		for j, arg := range w.Args {
			v.value(o.File, fmt.Sprintf("%s.args[%d]", wPath, j), arg, expr.Request, false)
		}
	}
	v.response(o.File, path+".response", o.Response)
}
