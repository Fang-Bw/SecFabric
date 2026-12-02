// Package expr implements the SFP CEL dialect. Programs are immutable and safe
// for concurrent evaluation; activations belong to one invocation.
package expr

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/common/ast"
	"github.com/google/cel-go/ext"
	"github.com/google/cel-go/interpreter"
	"github.com/google/uuid"
)

type Stage string

const (
	DataMap        Stage = "data-map"
	DataPushdown   Stage = "data-pushdown"
	Request        Stage = "request"
	Authentication Stage = "authentication"
	LoginResponse  Stage = "login-response"
	Signature      Stage = "signature"
	Response       Stage = "response"
	Binding        Stage = "binding"
	Verification   Stage = "verification"
	Assertion      Stage = "assertion"
)

var variables = map[Stage][]string{
	DataMap:        {"r"},
	DataPushdown:   {"q"},
	Request:        {"input", "config", "secret", "auth", "op"},
	Authentication: {"config", "secret", "auth"},
	LoginResponse:  {"config", "resp", "auth"},
	Signature:      {"input", "config", "secret", "auth", "vars", "request"},
	Response:       {"input", "config", "resp"},
	Binding:        {"config", "cap", "steps"},
	Verification:   {"config", "cap", "steps", "result"},
	Assertion:      {"config", "input", "result", "output"},
}

type Options struct {
	Enums     map[string]map[string]any
	CostLimit uint64
	Now       func() time.Time
	UUID      func() string
}

const exprCacheLimit = 4096

type Engine struct {
	options Options
	mu      sync.RWMutex
	cache   map[string]*Program
	envs    map[Stage]*cel.Env
}
type Program struct {
	engine      *Engine
	program     cel.Program
	identifiers map[string]bool
}

func New(o Options) *Engine {
	if o.CostLimit == 0 {
		o.CostLimit = 1_000_000
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.UUID == nil {
		o.UUID = uuid.NewString
	}
	return &Engine{options: o, cache: map[string]*Program{}, envs: map[Stage]*cel.Env{}}
}
func (e *Engine) Now() time.Time { return e.options.Now() }
func (e *Engine) envFor(stage Stage) (*cel.Env, error) {
	e.mu.RLock()
	env := e.envs[stage]
	e.mu.RUnlock()
	if env != nil {
		return env, nil
	}
	names, ok := variables[stage]
	if !ok {
		return nil, fmt.Errorf("unknown expression stage %q", stage)
	}
	opts := []cel.EnvOption{ext.Strings(), ext.Lists(), ext.Encoders(), cel.Variable("now", cel.TimestampType)}
	opts = append(opts, e.functions()...)
	if stage == DataMap {
		opts = append(opts, e.enumMap())
	}
	for _, name := range names {
		opts = append(opts, cel.Variable(name, cel.DynType))
	}
	built, err := cel.NewEnv(opts...)
	if err != nil {
		return nil, err
	}
	e.mu.Lock()
	if existing := e.envs[stage]; existing != nil {
		e.mu.Unlock()
		return existing, nil
	}
	e.envs[stage] = built
	e.mu.Unlock()
	return built, nil
}
func (e *Engine) Compile(stage Stage, source string) (*Program, error) {
	key := string(stage) + "\x00" + source
	e.mu.RLock()
	cached := e.cache[key]
	e.mu.RUnlock()
	if cached != nil {
		return cached, nil
	}
	env, err := e.envFor(stage)
	if err != nil {
		return nil, err
	}
	tree, issues := env.Compile(source)
	if issues.Err() != nil {
		return nil, compilationError(stage, issues)
	}
	if err := validateFunctionArguments(tree.NativeRep().Expr()); err != nil {
		return nil, err
	}
	if err := validateAESArguments(tree.NativeRep().Expr()); err != nil {
		return nil, err
	}
	if err := validateCryptoCost(env, tree, e.options.CostLimit); err != nil {
		return nil, err
	}
	prog, err := env.Program(tree, cel.CostLimit(e.options.CostLimit), cel.CostTracking(cryptoCostEstimator{}), cel.InterruptCheckFrequency(64))
	if err != nil {
		return nil, err
	}
	p := &Program{engine: e, program: prog, identifiers: map[string]bool{}}
	ast.PreOrderVisit(tree.NativeRep().Expr(), ast.NewExprVisitor(func(x ast.Expr) {
		if x.Kind() == ast.IdentKind {
			p.identifiers[x.AsIdent()] = true
		}
	}))
	e.mu.Lock()
	if existing := e.cache[key]; existing != nil {
		e.mu.Unlock()
		return existing, nil
	}
	if len(e.cache) >= exprCacheLimit {
		clear(e.cache)
	}
	e.cache[key] = p
	e.mu.Unlock()
	return p, nil
}

func compilationError(stage Stage, issues *cel.Issues) error {
	if stage != Verification && stage != Assertion {
		return issues.Err()
	}
	// Inspect checker diagnostics rather than source text: quoted strings,
	// comments and locally bound comprehension variables are not HTTP resp.
	for _, issue := range issues.Errors() {
		if strings.HasPrefix(issue.Message, "undeclared reference to 'resp'") {
			return fmt.Errorf("%w; `resp` is only available in response mapping; use `result` here", issues.Err())
		}
	}
	return issues.Err()
}

func (p *Program) Uses(name string) bool { return p.identifiers[name] }

// Eval bounds computation by deterministic CEL cost and the caller's context.
// Scheduler pauses must not consume a separate per-expression/record budget.
func (p *Program) Eval(ctx context.Context, values map[string]any) (any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	activation := make(map[string]any, len(values)+1)
	for k, v := range values {
		activation[k] = v
	}
	if at, ok := ctx.Value(nowKey{}).(time.Time); ok {
		activation["now"] = at
	}
	if _, ok := activation["now"]; !ok {
		activation["now"] = p.engine.Now()
	}
	out, _, err := p.program.ContextEval(ctx, activation)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		if _, ok := err.(interpreter.EvalCancelledError); ok {
			return nil, fmt.Errorf("SF_EXPR_LIMIT: evaluation cost exceeded")
		}
		return nil, fmt.Errorf("SF_EXPR_EVAL: %w", err)
	}
	value, err := native(out)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return value, err
}
