package executor

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/JimWen/secfabric/internal/egress"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/time/rate"
)

const (
	sqlDefaultLimit   = 5000
	sqlMaxLimit       = 50000
	sqlMaxBoundArgs   = 1000
	sqlMaxColumnBytes = 256 * 1024
	mysqlEgressNetID  = "secfabric-egress"
)

type sqlEgressKey struct{}

func init() {
	// 屏蔽底层驱动直接向 stderr 输出未脱敏原始帧报错，统一收口到执行器脱敏错误链。
	_ = mysql.SetLogger(log.New(io.Discard, "", 0))
	// 注册受控 MySQL/Doris TCP 拨号器：每次连接从 context 读取当前执行器的 egress.Policy，避免任何全局可变状态冲突。
	mysql.RegisterDialContext(mysqlEgressNetID, func(ctx context.Context, addr string) (net.Conn, error) {
		policy, _ := ctx.Value(sqlEgressKey{}).(*egress.Policy)
		return policy.DialContext(ctx, "tcp", addr)
	})
}

type sqlDeviceState struct {
	fingerprint [32]byte
	db          *sql.DB
	placeholder string
	limiter     *rate.Limiter
	sem         chan struct{}
	timeout     time.Duration
	maxBytes    int64
	insecure    bool
}

func (s *sqlDeviceState) close() {
	if s != nil && s.db != nil {
		_ = s.db.Close()
	}
}

type resolvedSQLConn struct {
	dialect      string
	host         string
	port         int
	database     string
	username     string
	password     string
	tlsMode      string
	insecure     bool
	timeout      time.Duration
	maxOpenConns int
	maxBytes     int64
	rateLimit    pkgspec.RateLimit
	params       map[string]string
}

var forbiddenMySQLParams = map[string]bool{
	"allowallfiles":     true,
	"allowoldpasswords": true,
	"multistatements":   true,
	"interpolateparams": true,
	"tls":               true,
}

func (e *Executor) invokeSQL(ctx context.Context, d Device, op pkgspec.Operation, normalized any, limit int) (Result, error) {
	if op.Kind != "readonly" || (d.PackageRef.Connector.SQL.ReadOnly != nil && !*d.PackageRef.Connector.SQL.ReadOnly) {
		return Result{}, failure("SF_UPSTREAM_PROTOCOL", "sql transport only permits readonly operations", nil)
	}
	if op.SQL == nil {
		return Result{}, failure("SF_OPERATION_NOT_FOUND", "sql operation definition is missing", nil)
	}
	if err := pkgspec.ValidateSQLTemplate(*op.SQL); err != nil {
		return Result{}, failure("SF_UPSTREAM_PROTOCOL", err.Error(), nil)
	}

	vars := map[string]any{
		"input":  normalized,
		"config": nonNil(d.Config),
		"secret": nonNil(d.Secret),
		"auth":   map[string]any{},
		"now":    e.expr.Now(),
	}
	state, err := e.sqlState(ctx, d, vars)
	if err != nil {
		return Result{}, err
	}

	effectiveLimit := limit
	if effectiveLimit <= 0 {
		effectiveLimit = sqlDefaultLimit
	}
	if effectiveLimit > sqlMaxLimit {
		effectiveLimit = sqlMaxLimit
	}

	query, boundArgs, err := e.buildSQLQuery(ctx, *op.SQL, vars, effectiveLimit+1, state.placeholder)
	if err != nil {
		return Result{}, err
	}

	select {
	case state.sem <- struct{}{}:
		defer func() { <-state.sem }()
	case <-ctx.Done():
		return Result{}, failure("SF_UPSTREAM_TIMEOUT", "database concurrency wait timed out", nil)
	}
	if err := state.limiter.Wait(ctx); err != nil {
		return Result{}, failure("SF_UPSTREAM_TIMEOUT", "database rate limiter wait timed out", nil)
	}

	queryCtx, cancel := context.WithTimeout(context.WithValue(ctx, sqlEgressKey{}, e.options.Egress), state.timeout)
	defer cancel()

	var items []any
	truncated := false
	if e.options.SQLQueryHook != nil {
		if hookedRows, matched, hookErr := e.options.SQLQueryHook(queryCtx, query, boundArgs); matched {
			if hookErr != nil {
				return Result{InsecureTLS: state.insecure}, classifySQLError(hookErr)
			}
			if len(hookedRows) > effectiveLimit {
				truncated = true
				hookedRows = hookedRows[:effectiveLimit]
			}
			items = make([]any, len(hookedRows))
			for i := range hookedRows {
				items[i] = hookedRows[i]
			}
			return e.shapeSQLResult(ctx, op.Response, vars, items, truncated, state.insecure)
		}
	}

	rows, err := state.db.QueryContext(queryCtx, query, boundArgs...)
	if err != nil {
		return Result{InsecureTLS: state.insecure}, classifySQLError(err)
	}
	defer rows.Close()

	items, truncated, err = scanSQLRows(rows, effectiveLimit, state.maxBytes)
	if err != nil {
		return Result{InsecureTLS: state.insecure}, err
	}
	return e.shapeSQLResult(ctx, op.Response, vars, items, truncated, state.insecure)
}

func (e *Executor) shapeSQLResult(ctx context.Context, spec pkgspec.Response, vars map[string]any, items []any, truncated, insecure bool) (Result, error) {
	r := Result{
		Status:      200,
		Pages:       1,
		Items:       items,
		Total:       int64(len(items)),
		Data:        map[string]any{"items": items, "count": int64(len(items))},
		Truncated:   truncated,
		InsecureTLS: insecure,
	}
	vars["resp"] = map[string]any{
		"status": 200,
		"rows":   items,
		"count":  int64(len(items)),
	}
	if spec.Success != "" {
		ok, err := e.predicate(ctx, expr.Response, spec.Success, vars)
		if err != nil {
			return r, err
		}
		if !ok {
			return r, failure("SF_UPSTREAM_ERROR", "upstream SQL assertion failed", nil)
		}
	}
	if spec.Data != "" {
		val, err := e.expression(ctx, expr.Response, spec.Data, vars)
		if err != nil {
			return r, err
		}
		r.Data = val
	}
	if spec.Items != "" {
		val, err := e.expression(ctx, expr.Response, spec.Items, vars)
		if err != nil {
			return r, err
		}
		list, ok := val.([]any)
		if !ok {
			return r, failure("SF_UPSTREAM_PROTOCOL", "response.items must be a list", nil)
		}
		r.Items = list
	}
	if spec.Total != "" {
		val, err := e.expression(ctx, expr.Response, spec.Total, vars)
		if err != nil {
			return r, err
		}
		total, err := responseTotal(val)
		if err != nil {
			return r, err
		}
		r.Total = total
	}
	return r, nil
}

func (e *Executor) sqlState(ctx context.Context, d Device, vars map[string]any) (*sqlDeviceState, error) {
	conn, err := e.resolveSQLConn(ctx, d, vars)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal([]any{d.Config, d.Secret, d.PackageRef.Connector.SQL, d.RateLimit, d.MaxConcurrency, conn.host, conn.port, conn.database, conn.username, conn.tlsMode})
	if err != nil {
		return nil, failure("SF_UPSTREAM_PROTOCOL", "device settings must be JSON values", nil)
	}
	fp := sha256.Sum256(raw)

	e.mu.Lock()
	if existing := e.sqlDevices[d.ID]; existing != nil && existing.fingerprint == fp {
		e.mu.Unlock()
		return existing, nil
	}
	old := e.sqlDevices[d.ID]
	delete(e.sqlDevices, d.ID)
	e.mu.Unlock()
	if old != nil {
		old.close()
	}

	db, placeholder, err := e.openSQLPool(ctx, conn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(conn.maxOpenConns)
	// 单设备默认仅保留至多 1 个空闲连接并设 1 分钟空闲回收，降低客户只读库长期占位压力。
	db.SetMaxIdleConns(min(1, conn.maxOpenConns))
	db.SetConnMaxLifetime(15 * time.Minute)
	db.SetConnMaxIdleTime(1 * time.Minute)

	next := &sqlDeviceState{
		fingerprint: fp,
		db:          db,
		placeholder: placeholder,
		limiter:     rate.NewLimiter(rate.Limit(conn.rateLimit.RPS), conn.rateLimit.Burst),
		sem:         make(chan struct{}, conn.maxOpenConns),
		timeout:     conn.timeout,
		maxBytes:    conn.maxBytes,
		insecure:    conn.insecure,
	}
	e.mu.Lock()
	if raced := e.sqlDevices[d.ID]; raced != nil && raced.fingerprint == fp {
		e.mu.Unlock()
		next.close()
		return raced, nil
	}
	if prev := e.sqlDevices[d.ID]; prev != nil {
		prev.close()
	}
	e.sqlDevices[d.ID] = next
	e.mu.Unlock()
	return next, nil
}

func (e *Executor) resolveSQLConn(ctx context.Context, d Device, vars map[string]any) (resolvedSQLConn, error) {
	c := d.PackageRef.Connector.SQL
	out := resolvedSQLConn{dialect: strings.ToLower(strings.TrimSpace(c.Dialect)), params: map[string]string{}}

	host, err := e.text(ctx, expr.Authentication, c.Host, vars, false)
	if err != nil {
		return out, err
	}
	out.host = strings.TrimSpace(host)
	if out.host == "" || strings.ContainsAny(out.host, " \t\r\n/@") {
		return out, failure("SF_INPUT_INVALID", "invalid SQL host", nil)
	}
	if err := e.options.Egress.CheckHost(out.host); err != nil {
		return out, failure("SF_EGRESS_DENIED", err.Error(), nil)
	}

	out.port, err = e.resolveSQLPort(ctx, out.dialect, c.Port, vars)
	if err != nil {
		return out, err
	}

	out.database, err = e.text(ctx, expr.Authentication, c.Database, vars, false)
	if err != nil {
		return out, err
	}
	if strings.TrimSpace(out.database) == "" {
		return out, failure("SF_INPUT_INVALID", "SQL database name is required", nil)
	}

	out.username, err = e.text(ctx, expr.Authentication, c.Username, vars, false)
	if err != nil {
		return out, err
	}
	if strings.TrimSpace(out.username) == "" {
		return out, failure("SF_INPUT_INVALID", "SQL username is required", nil)
	}

	if c.Password != "" {
		out.password, err = e.text(ctx, expr.Authentication, c.Password, vars, false)
		if err != nil {
			return out, err
		}
		rememberValues(ctx, out.password)
	}

	out.tlsMode, out.insecure, err = e.resolveSQLTLS(ctx, c.TLSMode, vars)
	if err != nil {
		return out, err
	}

	out.timeout = 15 * time.Second
	if c.Timeout != "" {
		out.timeout, err = time.ParseDuration(c.Timeout)
		if err != nil || out.timeout <= 0 {
			return out, failure("SF_UPSTREAM_PROTOCOL", "invalid SQL timeout", nil)
		}
	}

	out.maxOpenConns = c.MaxOpenConns
	if d.MaxConcurrency > 0 {
		out.maxOpenConns = d.MaxConcurrency
	}
	if out.maxOpenConns <= 0 {
		out.maxOpenConns = 4
	}

	out.rateLimit = c.RateLimit
	if d.RateLimit != nil {
		out.rateLimit = *d.RateLimit
	}
	if out.rateLimit.RPS == 0 {
		out.rateLimit = pkgspec.RateLimit{RPS: 5, Burst: 10}
	}
	if out.rateLimit.RPS <= 0 || out.rateLimit.Burst <= 0 {
		return out, failure("SF_UPSTREAM_PROTOCOL", "invalid SQL rate limit", nil)
	}

	out.maxBytes, err = pkgspec.ResponseLimit(c.MaxResponseBytes)
	if err != nil {
		return out, failure("SF_UPSTREAM_PROTOCOL", err.Error(), nil)
	}

	for k, v := range c.Params {
		if forbiddenMySQLParams[strings.ToLower(strings.TrimSpace(k))] {
			return out, failure("SF_UPSTREAM_PROTOCOL", "forbidden SQL driver parameter: "+k, nil)
		}
		out.params[k] = v
	}
	return out, nil
}

func (e *Executor) resolveSQLPort(ctx context.Context, dialect string, raw any, vars map[string]any) (int, error) {
	defaultPort := 9030
	switch dialect {
	case "mysql":
		defaultPort = 3306
	case "postgres":
		defaultPort = 5432
	}
	if raw == nil || raw == "" {
		return defaultPort, nil
	}
	val, err := e.value(ctx, expr.Authentication, raw, vars, false)
	if err != nil {
		return 0, err
	}
	var port int
	switch n := val.(type) {
	case int:
		port = n
	case int64:
		port = int(n)
	case float64:
		port = int(n)
	case string:
		if strings.TrimSpace(n) == "" {
			return defaultPort, nil
		}
		port, err = strconv.Atoi(strings.TrimSpace(n))
		if err != nil {
			return 0, failure("SF_INPUT_INVALID", "SQL port must be an integer", nil)
		}
	default:
		return 0, failure("SF_INPUT_INVALID", "SQL port must be an integer", nil)
	}
	if port < 1 || port > 65535 {
		return 0, failure("SF_INPUT_INVALID", "SQL port out of range 1..65535", nil)
	}
	return port, nil
}

func (e *Executor) resolveSQLTLS(ctx context.Context, raw any, vars map[string]any) (string, bool, error) {
	if raw == nil || raw == "" {
		return "false", false, nil
	}
	val, err := e.value(ctx, expr.Authentication, raw, vars, false)
	if err != nil {
		return "", false, err
	}
	switch v := val.(type) {
	case bool:
		if v {
			return "true", false, nil
		}
		return "false", false, nil
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "", "false", "disable":
			return "false", false, nil
		case "true", "verify-full":
			return "true", false, nil
		case "skip-verify", "require":
			return "skip-verify", true, nil
		case "preferred":
			return "preferred", false, nil
		}
	}
	return "", false, failure("SF_INPUT_INVALID", "tlsMode must be false, true, skip-verify, or preferred", nil)
}

func (e *Executor) openSQLPool(ctx context.Context, conn resolvedSQLConn) (*sql.DB, string, error) {
	if e.options.SQLOpen != nil {
		db, ph, err := e.options.SQLOpen(ctx, conn.dialect, conn.host, conn.port, conn.database, conn.username, conn.password)
		if err != nil {
			return nil, "", classifySQLError(err)
		}
		if ph == "" {
			ph = "?"
		}
		return db, ph, nil
	}

	switch conn.dialect {
	case "doris", "mysql":
		cfg := mysql.NewConfig()
		cfg.User = conn.username
		cfg.Passwd = conn.password
		cfg.Net = mysqlEgressNetID
		cfg.Addr = net.JoinHostPort(conn.host, strconv.Itoa(conn.port))
		cfg.DBName = conn.database
		cfg.Timeout = conn.timeout
		cfg.ReadTimeout = conn.timeout
		cfg.WriteTimeout = conn.timeout
		// Doris FE 的 MySQL Wire 协议对带 LIMIT ? 的通用分析查询不支持服务端二进制 COM_STMT_PREPARE，
		// 需开启驱动层安全转义参数插值（InterpolateParams）；同时严格保持 MultiStatements = false 在协议握手层阻断多语句执行。
		cfg.MultiStatements = false
		cfg.InterpolateParams = conn.dialect == "doris"
		cfg.AllowNativePasswords = true
		cfg.CheckConnLiveness = true
		cfg.TLSConfig = conn.tlsMode
		params := SQLSessionParams(conn.dialect, conn.timeout, conn.params)
		if len(params) > 0 {
			cfg.Params = params
		}
		connector, err := mysql.NewConnector(cfg)
		if err != nil {
			return nil, "", failure("SF_UPSTREAM_PROTOCOL", "invalid MySQL/Doris connector configuration", nil)
		}
		return sql.OpenDB(connector), "?", nil

	case "postgres":
		sslMode := "disable"
		switch conn.tlsMode {
		case "true":
			sslMode = "verify-full"
		case "skip-verify":
			sslMode = "require"
		case "preferred":
			sslMode = "prefer"
		}
		q := url.Values{"sslmode": []string{sslMode}}
		for k, v := range SQLSessionParams("postgres", conn.timeout, conn.params) {
			q.Set(k, v)
		}
		dsnURL := url.URL{
			Scheme:   "postgres",
			User:     url.UserPassword(conn.username, conn.password),
			Host:     net.JoinHostPort(conn.host, strconv.Itoa(conn.port)),
			Path:     "/" + conn.database,
			RawQuery: q.Encode(),
		}
		rememberValues(ctx, dsnURL.String())
		pgCfg, err := pgx.ParseConfig(dsnURL.String())
		if err != nil {
			return nil, "", failure("SF_UPSTREAM_PROTOCOL", "invalid PostgreSQL configuration", nil)
		}
		pgCfg.ConnectTimeout = conn.timeout
		pgCfg.DialFunc = func(dialCtx context.Context, network, addr string) (net.Conn, error) {
			return e.options.Egress.DialContext(dialCtx, network, addr)
		}
		return stdlib.OpenDB(*pgCfg), "$", nil

	default:
		return nil, "", failure("SF_UPSTREAM_PROTOCOL", "unsupported SQL dialect: "+conn.dialect, nil)
	}
}

// SQLSessionParams 生成方言对应的连接会话只读标记与服务端查询超时参数，
// 防止仅依赖客户端 ctx 超时取消而导致数据库服务端残留慢查询扫描。
func SQLSessionParams(dialect string, timeout time.Duration, extra map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range extra {
		out[k] = v
	}
	switch strings.ToLower(strings.TrimSpace(dialect)) {
	case "postgres":
		out["default_transaction_read_only"] = "on"
		if timeout > 0 {
			if _, ok := out["statement_timeout"]; !ok {
				out["statement_timeout"] = strconv.FormatInt(timeout.Milliseconds(), 10)
			}
		}
	case "mysql":
		out["transaction_read_only"] = "1"
		if timeout > 0 {
			if _, ok := out["max_execution_time"]; !ok {
				out["max_execution_time"] = strconv.FormatInt(timeout.Milliseconds(), 10)
			}
		}
	case "doris":
		if timeout > 0 {
			if _, ok := out["query_timeout"]; !ok {
				secs := int((timeout + time.Second - 1) / time.Second)
				if secs < 1 {
					secs = 1
				}
				out["query_timeout"] = strconv.Itoa(secs)
			}
		}
	}
	return out
}

func resolveSQLIdentifiers(defs map[string]pkgspec.SQLIdentifier, vars map[string]any) (map[string]string, error) {
	if len(defs) == 0 {
		return nil, nil
	}
	cfg, _ := vars["config"].(map[string]any)
	out := make(map[string]string, len(defs))
	for key, def := range defs {
		candidate := def.Default
		if def.FromConfig != "" && cfg != nil {
			if raw, ok := cfg[def.FromConfig]; ok {
				if text, isStr := raw.(string); isStr && strings.TrimSpace(text) != "" {
					candidate = strings.TrimSpace(text)
				}
			}
		}
		if err := pkgspec.ValidateSQLIdentifierValue(candidate); err != nil {
			return nil, failure("SF_INPUT_INVALID", "invalid SQL identifier configuration for "+key, nil)
		}
		out[key] = candidate
	}
	return out, nil
}

func substituteSQLIdentifiers(fragment string, idents map[string]string) string {
	if len(idents) == 0 || !strings.Contains(fragment, "{{") {
		return fragment
	}
	var out strings.Builder
	out.Grow(len(fragment))
	var quote rune
	for i := 0; i < len(fragment); i++ {
		ch := rune(fragment[i])
		if quote != 0 {
			out.WriteByte(fragment[i])
			if ch == '\\' && i+1 < len(fragment) {
				i++
				out.WriteByte(fragment[i])
				continue
			}
			if ch == quote {
				if i+1 < len(fragment) && rune(fragment[i+1]) == quote {
					i++
					out.WriteByte(fragment[i])
					continue
				}
				quote = 0
			}
			continue
		}
		if ch == '\'' || ch == '"' {
			quote = ch
			out.WriteByte(fragment[i])
			continue
		}
		if i+1 < len(fragment) && fragment[i] == '{' && fragment[i+1] == '{' {
			if end := strings.Index(fragment[i+2:], "}}"); end >= 0 {
				key := fragment[i+2 : i+2+end]
				if val, ok := idents[key]; ok {
					out.WriteString(val)
					i += 2 + end + 1
					continue
				}
			}
		}
		out.WriteByte(fragment[i])
	}
	return out.String()
}

func (e *Executor) buildSQLQuery(ctx context.Context, spec pkgspec.SQLQuery, vars map[string]any, fetchLimit int, placeholder string) (string, []any, error) {
	idents, err := resolveSQLIdentifiers(spec.Identifiers, vars)
	if err != nil {
		return "", nil, err
	}
	var boundArgs []any
	selectTemplate := substituteSQLIdentifiers(spec.Select, idents)
	selectSQL, err := e.expandSQLFragment(ctx, selectTemplate, spec.Args, vars, &boundArgs)
	if err != nil {
		return "", nil, err
	}

	var activeClauses []string
	dynamicWhereMatched := 0
	for _, w := range spec.Where {
		if w.When != "" {
			include, predErr := e.predicate(ctx, expr.Request, w.When, vars)
			if predErr != nil {
				return "", nil, predErr
			}
			if !include {
				continue
			}
		}
		if trimmedWhen := strings.TrimSpace(strings.ToLower(w.When)); trimmedWhen != "" && trimmedWhen != "true" {
			dynamicWhereMatched++
		}
		clauseTemplate := substituteSQLIdentifiers(w.Clause, idents)
		expanded, clauseErr := e.expandSQLFragment(ctx, clauseTemplate, w.Args, vars, &boundArgs)
		if clauseErr != nil {
			return "", nil, clauseErr
		}
		activeClauses = append(activeClauses, "("+strings.TrimSpace(expanded)+")")
	}
	if spec.RequirePushdown && dynamicWhereMatched == 0 {
		return "", nil, failure("SF_FILTER_REQUIRED", "SQL operation requires at least one pushdown filter", nil)
	}

	var query strings.Builder
	query.WriteString(strings.TrimSpace(selectSQL))
	if len(activeClauses) > 0 {
		// 若主 SELECT 已包含静态 WHERE（如 WHERE is_deleted = 0），则以 AND 追加；否则自动补 WHERE。
		if hasTopLevelWhere(selectSQL) {
			query.WriteString(" AND ")
		} else {
			query.WriteString(" WHERE ")
		}
		query.WriteString(strings.Join(activeClauses, " AND "))
	}
	if groupBy := strings.TrimSpace(substituteSQLIdentifiers(spec.GroupBy, idents)); groupBy != "" {
		query.WriteString(" GROUP BY ")
		query.WriteString(groupBy)
	}
	if orderBy := strings.TrimSpace(substituteSQLIdentifiers(spec.OrderBy, idents)); orderBy != "" {
		query.WriteString(" ORDER BY ")
		query.WriteString(orderBy)
	}
	query.WriteString(" LIMIT ?")
	boundArgs = append(boundArgs, fetchLimit)

	if len(boundArgs) > sqlMaxBoundArgs {
		return "", nil, failure("SF_INPUT_INVALID", "SQL query exceeds maximum bound parameter budget", nil)
	}

	finalSQL := query.String()
	if placeholder == "$" {
		finalSQL = rewriteNumberedPlaceholders(finalSQL)
	}
	return finalSQL, boundArgs, nil
}

func (e *Executor) expandSQLFragment(ctx context.Context, fragment string, argExprs []string, vars map[string]any, boundArgs *[]any) (string, error) {
	evaled := make([]any, len(argExprs))
	for i, exprSrc := range argExprs {
		v, err := e.value(ctx, expr.Request, exprSrc, vars, false)
		if err != nil {
			return "", err
		}
		evaled[i] = v
	}

	var out strings.Builder
	out.Grow(len(fragment) + 16)
	argIdx := 0
	var quote rune
	for i := 0; i < len(fragment); i++ {
		ch := rune(fragment[i])
		if quote != 0 {
			out.WriteByte(fragment[i])
			if ch == '\\' && i+1 < len(fragment) {
				i++
				out.WriteByte(fragment[i])
				continue
			}
			if ch == quote {
				if i+1 < len(fragment) && rune(fragment[i+1]) == quote {
					i++
					out.WriteByte(fragment[i])
					continue
				}
				quote = 0
			}
			continue
		}
		if ch == '\'' || ch == '"' {
			quote = ch
			out.WriteByte(fragment[i])
			continue
		}
		if ch == '?' {
			if argIdx >= len(evaled) {
				return "", failure("SF_UPSTREAM_PROTOCOL", "SQL placeholder count exceeds args", nil)
			}
			val := evaled[argIdx]
			argIdx++
			if sliceVals, isSlice := toSQLSlice(val); isSlice {
				if len(sliceVals) == 0 {
					return "", failure("SF_INPUT_INVALID", "SQL IN clause list must not be empty", nil)
				}
				for j, item := range sliceVals {
					if j > 0 {
						out.WriteString(", ")
					}
					out.WriteByte('?')
					scalar, err := toSQLScalar(item)
					if err != nil {
						return "", err
					}
					*boundArgs = append(*boundArgs, scalar)
				}
				continue
			}
			out.WriteByte('?')
			scalar, err := toSQLScalar(val)
			if err != nil {
				return "", err
			}
			*boundArgs = append(*boundArgs, scalar)
			continue
		}
		out.WriteByte(fragment[i])
	}
	return out.String(), nil
}

func toSQLSlice(v any) ([]any, bool) {
	if v == nil {
		return nil, false
	}
	if b, ok := v.([]byte); ok {
		_ = b
		return nil, false
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return nil, false
	}
	out := make([]any, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		out[i] = rv.Index(i).Interface()
	}
	return out, true
}

func toSQLScalar(v any) (any, error) {
	switch val := v.(type) {
	case nil, string, bool, int, int64, int32, float64, float32, time.Time:
		return val, nil
	case json.Number:
		if i, err := val.Int64(); err == nil {
			return i, nil
		}
		if f, err := val.Float64(); err == nil {
			return f, nil
		}
		return val.String(), nil
	default:
		return nil, failure("SF_INPUT_INVALID", "unsupported SQL bound parameter type", nil)
	}
}

func hasTopLevelWhere(selectSQL string) bool {
	depth := 0
	var quote rune
	upper := strings.ToUpper(selectSQL)
	for i := 0; i < len(upper); i++ {
		ch := rune(upper[i])
		if quote != 0 {
			if ch == '\\' && i+1 < len(upper) {
				i++
				continue
			}
			if ch == quote {
				quote = 0
			}
			continue
		}
		switch ch {
		case '\'', '"':
			quote = ch
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		default:
			if depth == 0 && strings.HasPrefix(upper[i:], "WHERE") {
				prevOK := i == 0 || !isIdentChar(upper[i-1])
				nextOK := i+5 < len(upper) && !isIdentChar(upper[i+5])
				if prevOK && nextOK {
					return true
				}
			}
		}
	}
	return false
}

func isIdentChar(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

func rewriteNumberedPlaceholders(sqlText string) string {
	var out strings.Builder
	out.Grow(len(sqlText) + 16)
	index := 1
	var quote rune
	for i := 0; i < len(sqlText); i++ {
		ch := rune(sqlText[i])
		if quote != 0 {
			out.WriteByte(sqlText[i])
			if ch == '\\' && i+1 < len(sqlText) {
				i++
				out.WriteByte(sqlText[i])
				continue
			}
			if ch == quote {
				if i+1 < len(sqlText) && rune(sqlText[i+1]) == quote {
					i++
					out.WriteByte(sqlText[i])
					continue
				}
				quote = 0
			}
			continue
		}
		if ch == '\'' || ch == '"' {
			quote = ch
			out.WriteByte(sqlText[i])
			continue
		}
		if ch == '?' {
			out.WriteByte('$')
			out.WriteString(strconv.Itoa(index))
			index++
			continue
		}
		out.WriteByte(sqlText[i])
	}
	return out.String()
}

func scanSQLRows(rows *sql.Rows, limit int, maxBytes int64) ([]any, bool, error) {
	cols, err := rows.Columns()
	if err != nil {
		return nil, false, classifySQLError(err)
	}
	items := []any{}
	truncated := false
	var totalBytes int64
	rawVals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range rawVals {
		ptrs[i] = &rawVals[i]
	}

	for rows.Next() {
		if len(items) >= limit {
			truncated = true
			break
		}
		for i := range rawVals {
			rawVals[i] = nil
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, false, classifySQLError(err)
		}
		record := make(map[string]any, len(cols))
		for i, col := range cols {
			norm, size, cellTruncated := normalizeSQLValue(rawVals[i])
			if cellTruncated {
				truncated = true
			}
			totalBytes += int64(len(col)) + size
			if totalBytes > maxBytes {
				return nil, false, failure("SF_UPSTREAM_PROTOCOL", "SQL result set exceeds maxResponseBytes", nil)
			}
			record[col] = norm
		}
		items = append(items, record)
	}
	if err := rows.Err(); err != nil {
		return nil, false, classifySQLError(err)
	}
	return items, truncated, nil
}

func truncateUTF8String(s string, maxBytes int) (string, bool) {
	if len(s) <= maxBytes {
		return s, false
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut], true
}

func normalizeSQLValue(v any) (any, int64, bool) {
	switch val := v.(type) {
	case nil:
		return nil, 4, false
	case []byte:
		s, truncated := truncateUTF8String(string(val), sqlMaxColumnBytes)
		return s, int64(len(s)), truncated
	case string:
		s, truncated := truncateUTF8String(val, sqlMaxColumnBytes)
		return s, int64(len(s)), truncated
	case time.Time:
		s := val.UTC().Format(time.RFC3339Nano)
		return s, int64(len(s)), false
	case int64:
		return val, 8, false
	case float64:
		return val, 8, false
	case bool:
		return val, 1, false
	default:
		s, truncated := truncateUTF8String(fmt.Sprint(val), sqlMaxColumnBytes)
		return s, int64(len(s)), truncated
	}
}

func classifySQLError(err error) error {
	if err == nil {
		return nil
	}
	var typed *Error
	if errors.As(err, &typed) {
		return typed
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return failure("SF_UPSTREAM_TIMEOUT", "database query timed out", nil)
	}
	msg := err.Error()
	if strings.Contains(msg, "outside the global egress allowlist") || strings.Contains(msg, "socks5 Security.EgressProxy") {
		return failure("SF_EGRESS_DENIED", msg, nil)
	}
	var myErr *mysql.MySQLError
	if errors.As(err, &myErr) && (myErr.Number == 1044 || myErr.Number == 1045) {
		return failure("SF_UPSTREAM_AUTH", "database authentication or privilege denied", map[string]any{"code": int(myErr.Number)})
	}
	return failure("SF_UPSTREAM_ERROR", "upstream database query failed", nil)
}
