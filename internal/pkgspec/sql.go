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
	sqlIdentKeyRegex   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	sqlIdentValRegex   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)?$`)
	sqlIdentRefRegex   = regexp.MustCompile(`\{\{([^}]*)\}\}`)
	sqlReservedIdents  = map[string]bool{
		"SELECT": true, "FROM": true, "WHERE": true, "JOIN": true, "UNION": true,
		"INSERT": true, "UPDATE": true, "DELETE": true, "DROP": true, "ALTER": true,
		"CREATE": true, "TRUNCATE": true, "REPLACE": true, "EXEC": true, "EXECUTE": true,
		"INTO": true, "OUTFILE": true, "DUMPFILE": true, "SLEEP": true, "BENCHMARK": true,
		"SET": true, "GRANT": true, "REVOKE": true, "PRAGMA": true, "ATTACH": true,
		"CALL": true, "HAVING": true, "ORDER": true, "GROUP": true, "LIMIT": true,
	}
)

// ValidateSQLIdentifierValue 对受控 SQL 标识符（如表名、库.表名）执行编译期与运行期双重白名单校验，
// 拒绝空格、引号、分号、注释、过长名及 SQL 关键字，只允许经 {{ident_key}} 替换而禁止任意字符拼接。
func ValidateSQLIdentifierValue(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || len(trimmed) > 128 || trimmed != raw {
		return fmt.Errorf("SQL identifier must be a non-empty trimmed identifier up to 128 characters")
	}
	if !sqlIdentValRegex.MatchString(trimmed) {
		return fmt.Errorf("SQL identifier must match table or schema.table format")
	}
	for _, part := range strings.Split(trimmed, ".") {
		if sqlReservedIdents[strings.ToUpper(part)] {
			return fmt.Errorf("SQL identifier cannot use reserved SQL keyword %q", part)
		}
	}
	return nil
}

// ValidateSQLTemplate 执行编译期与运行期双重静态 SQL 模板安全校验：
// 1. 严禁在 SQL 文本中直接写 ${...} 动态插值（所有动态值必须经 args 走驱动层 ? 参数绑定，从根源阻断 SQL 注入）；
// 2. 严禁分号多语句与 SQL 注释符（-- / /* */）；
// 3. 只读查询仅允许单条 SELECT，拒绝 INTO OUTFILE、锁表及 DDL/DML/DCL 关键字，且禁止硬编码 LIMIT（由执行器统一注入有界 LIMIT N+1）；
// 4. 静态校验未加引号的 ? 占位符数量与 args 数组长度严格一致。
func ValidateSQLTemplate(q SQLQuery) error {
	for key, def := range q.Identifiers {
		if !sqlIdentKeyRegex.MatchString(key) {
			return fmt.Errorf("invalid SQL identifier key %q", key)
		}
		if err := ValidateSQLIdentifierValue(def.Default); err != nil {
			return fmt.Errorf("identifiers.%s.default: %w", key, err)
		}
	}
	if err := checkSQLFragment("select", q.Select, len(q.Args), true, q.Identifiers); err != nil {
		return err
	}
	if !sqlSelectPrefix.MatchString(q.Select) {
		return fmt.Errorf("readonly SQL select must begin with SELECT")
	}
	for i, w := range q.Where {
		if err := checkSQLFragment(fmt.Sprintf("where[%d].clause", i), w.Clause, len(w.Args), true, q.Identifiers); err != nil {
			return err
		}
	}
	if q.GroupBy != "" {
		if err := checkSQLFragment("groupBy", q.GroupBy, 0, false, q.Identifiers); err != nil {
			return err
		}
	}
	if q.OrderBy != "" {
		if err := checkSQLFragment("orderBy", q.OrderBy, 0, false, q.Identifiers); err != nil {
			return err
		}
	}
	return nil
}

func checkSQLFragment(name, fragment string, expectedArgs int, allowPlaceholders bool, declaredIdents map[string]SQLIdentifier) error {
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
	var identErr error
	stripped = sqlIdentRefRegex.ReplaceAllStringFunc(stripped, func(match string) string {
		if identErr != nil {
			return match
		}
		key := match[2 : len(match)-2]
		if !sqlIdentKeyRegex.MatchString(key) {
			identErr = fmt.Errorf("%s: invalid SQL identifier placeholder %s", name, match)
			return match
		}
		if _, ok := declaredIdents[key]; !ok {
			identErr = fmt.Errorf("%s: undeclared SQL identifier placeholder %s", name, match)
			return match
		}
		return "sf_ident"
	})
	if identErr != nil {
		return identErr
	}
	if strings.Contains(stripped, "{{") || strings.Contains(stripped, "}}") {
		return fmt.Errorf("%s: malformed SQL identifier placeholder", name)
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
	props, _ := v.p.Connector.Credentials["properties"].(map[string]any)
	for key, def := range o.SQL.Identifiers {
		if def.FromConfig == "" {
			continue
		}
		prop, ok := props[def.FromConfig].(map[string]any)
		if !ok || prop["x-sf-secret"] == true || prop["type"] != "string" {
			v.issue(o.File, fmt.Sprintf("%s.sql.identifiers.%s.fromConfig", path, key), "identifier", "fromConfig must reference an existing non-secret string field in connector credentials")
		}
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
