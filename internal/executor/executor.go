// Package executor is the sole outbound HTTP boundary for device operations.
package executor

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/JimWen/secfabric/internal/egress"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/schema"
)

type Device struct {
	ID             string
	Config         map[string]any
	Secret         map[string]any
	PackageRef     *pkgspec.Package
	RateLimit      *pkgspec.RateLimit
	MaxConcurrency int
}
type Result struct {
	// MayHaveWritten is execution evidence, never part of API or expression output.
	MayHaveWritten bool  `json:"-"`
	Data           any   `json:"data"`
	Items          []any `json:"items"`
	Total          int64 `json:"total"`
	Status         int   `json:"status"`
	LatencyMs      int64 `json:"latencyMs"`
	Pages          int   `json:"pages"`
	Truncated      bool  `json:"truncated"`
	InsecureTLS    bool  `json:"insecureTLS"`
	Redacted       bool  `json:"redacted"`
}
type SQLOpenFunc func(ctx context.Context, dialect, host string, port int, database, username, password string) (*sql.DB, string, error)
type SQLQueryHook func(ctx context.Context, query string, args []any) ([]map[string]any, bool, error)

type Options struct {
	ReadOnly     bool
	Egress       *egress.Policy
	Expressions  *expr.Engine
	RetryDelay   time.Duration
	SQLOpen      SQLOpenFunc
	SQLQueryHook SQLQueryHook
}
type Executor struct {
	expr       *expr.Engine
	options    Options
	mu         sync.Mutex
	devices    map[string]*deviceState
	sqlDevices map[string]*sqlDeviceState
}
type InvokeOption func(*invokeOptions)
type invokeOptions struct{ limit int }

func WithLimit(limit int) InvokeOption { return func(o *invokeOptions) { o.limit = limit } }
func New(o Options) *Executor {
	if o.Expressions == nil {
		o.Expressions = expr.New(expr.Options{})
	}
	if o.RetryDelay == 0 {
		o.RetryDelay = 100 * time.Millisecond
	}
	return &Executor{expr: o.Expressions, options: o, devices: map[string]*deviceState{}, sqlDevices: map[string]*sqlDeviceState{}}
}

// SetSQLSandbox 供离线集成测试注入内存 SQLite 沙箱，替换真实外部 TCP 数据库连接。
func (e *Executor) SetSQLSandbox(open SQLOpenFunc, hook SQLQueryHook) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.options.SQLOpen = open
	e.options.SQLQueryHook = hook
}
func (e *Executor) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, s := range e.devices {
		s.closeIdleConnections()
	}
	e.devices = map[string]*deviceState{}
	for _, s := range e.sqlDevices {
		s.close()
	}
	e.sqlDevices = map[string]*sqlDeviceState{}
}
func (e *Executor) Forget(id string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if s := e.devices[id]; s != nil {
		s.closeIdleConnections()
		delete(e.devices, id)
	}
	if s := e.sqlDevices[id]; s != nil {
		s.close()
		delete(e.sqlDevices, id)
	}
}
func (e *Executor) Invoke(ctx context.Context, d Device, id string, input map[string]any, options ...InvokeOption) (result Result, err error) {
	started := time.Now()
	scope := &redactionScope{}
	ctx = context.WithValue(ctx, redactionKey{}, scope)
	defer func() {
		result.LatencyMs = time.Since(started).Milliseconds()
		secrets := map[string]any{"device": d.Secret, "sessions": scope.sessions, "proxy": e.options.Egress.Redactions()}
		result = redactResult(result, secrets)
		err = redactError(err, secrets)
	}()
	if d.PackageRef == nil {
		return result, failure("SF_OPERATION_NOT_FOUND", "package is not available", nil)
	}
	operation, ok := d.PackageRef.Operation(id)
	if !ok || d.PackageRef.IsHidden(id) {
		return result, failure("SF_OPERATION_NOT_FOUND", "operation is not available", nil)
	}
	if e.options.ReadOnly && operation.Kind != "readonly" {
		return result, failure("SF_LIVE_READONLY", "live execution requires readonly operations", nil)
	}
	if d.ID == "" {
		return result, failure("SF_UPSTREAM_PROTOCOL", "device id is required", nil)
	}
	if input == nil {
		input = map[string]any{}
	}
	normalized, err := validateInput(operation.Input, input)
	if err != nil {
		return result, err
	}
	opts := invokeOptions{}
	for _, option := range options {
		option(&opts)
	}
	if opts.limit < 0 {
		return result, failure("SF_INPUT_INVALID", "limit must not be negative", nil)
	}
	if operation.Compose != nil {
		return e.compose(ctx, d, operation, normalized, opts.limit)
	}
	if d.PackageRef.Connector.Transport == "sql" {
		return e.invokeSQL(ctx, d, operation, normalized, opts.limit)
	}
	operation = pkgspec.Merge(d.PackageRef.Connector, operation)
	vars := map[string]any{"input": normalized, "config": nonNil(d.Config), "secret": nonNil(d.Secret), "auth": map[string]any{}, "op": map[string]any{"params": nonNil(operation.Request.Params)}, "now": e.expr.Now()}
	state, err := e.state(d, vars, ctx)
	if err != nil {
		return result, err
	}
	result, err = e.pages(ctx, d, state, operation, vars, opts.limit)
	result.InsecureTLS = state.insecure
	return result, err
}
func validateInput(spec pkgspec.Schema, input map[string]any) (any, error) {
	if spec == nil {
		return input, nil
	}
	compiled, err := schema.Compile(spec)
	if err != nil {
		return nil, failure("SF_INPUT_INVALID", "invalid operation input schema", nil)
	}
	value, err := schema.Defaults(spec, input)
	if err == nil {
		err = compiled.Validate(value)
	}
	if err != nil {
		return nil, failure("SF_INPUT_INVALID", "input failed schema validation", map[string]any{"path": err.Error()})
	}
	return value, nil
}
func nonNil(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}
func (e *Executor) value(ctx context.Context, stage expr.Stage, v any, vars map[string]any, path bool) (any, error) {
	compiled, err := e.expr.Value(stage, v, path)
	if err != nil {
		return nil, failure("SF_EXPR_EVAL", "expression compilation failed", nil)
	}
	return compiled.Eval(ctx, vars)
}
func (e *Executor) expression(ctx context.Context, stage expr.Stage, s string, vars map[string]any) (any, error) {
	p, err := e.expr.Compile(stage, s)
	if err != nil {
		return nil, failure("SF_EXPR_EVAL", "expression compilation failed", nil)
	}
	return p.Eval(ctx, vars)
}
func (e *Executor) text(ctx context.Context, stage expr.Stage, v any, vars map[string]any, path bool) (string, error) {
	out, err := e.value(ctx, stage, v, vars, path)
	if err != nil {
		return "", err
	}
	if out == nil {
		return "", nil
	}
	switch out.(type) {
	case map[string]any, []any:
		return "", failure("SF_EXPR_EVAL", "expected scalar template value", nil)
	}
	return fmt.Sprint(out), nil
}
func (e *Executor) predicate(ctx context.Context, stage expr.Stage, s string, vars map[string]any) (bool, error) {
	v, err := e.expression(ctx, stage, s, vars)
	if err != nil {
		return false, err
	}
	b, ok := v.(bool)
	if !ok {
		return false, failure("SF_EXPR_EVAL", "predicate must return boolean", nil)
	}
	return b, nil
}
