package dispatch

import (
	"context"
	"slices"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/common/ast"
	"github.com/google/cel-go/parser"
)

var assignmentFields = []string{"assignment_group", "assignee"}

type assignmentCheck struct {
	node    ast.Expr
	info    *ast.SourceInfo
	fields  []string
	message string
}

func assignmentChecks(binding pkgspec.Binding) ([]assignmentCheck, error) {
	env, err := cel.NewEnv(cel.EnableMacroCallTracking())
	if err != nil {
		return nil, err
	}
	checks := []assignmentCheck{}
	for _, check := range binding.Precheck {
		tree, issues := env.Parse(check.Expr)
		if issues.Err() != nil {
			return nil, auth.Invalid("Assignment constraint is invalid")
		}
		for _, node := range conjunctions(tree.NativeRep().Expr()) {
			fields := referencedAssignments(node)
			if len(fields) > 0 {
				checks = append(checks, assignmentCheck{node, tree.NativeRep().SourceInfo(), fields, check.Message})
			}
		}
	}
	return checks, nil
}
func referencedAssignments(node ast.Expr) []string {
	fields := []string{}
	ast.PreOrderVisit(node, ast.NewExprVisitor(func(x ast.Expr) {
		field := capField(x)
		if slices.Contains(assignmentFields, field) && !slices.Contains(fields, field) {
			fields = append(fields, field)
		}
	}))
	slices.Sort(fields)
	return fields
}
func capField(node ast.Expr) string {
	if node.Kind() == ast.SelectKind && node.AsSelect().Operand().Kind() == ast.IdentKind && node.AsSelect().Operand().AsIdent() == "cap" {
		return node.AsSelect().FieldName()
	}
	if node.Kind() != ast.CallKind {
		return ""
	}
	call := node.AsCall()
	args := call.Args()
	if call.FunctionName() == "_[_]" && len(args) == 2 && args[0].Kind() == ast.IdentKind && args[0].AsIdent() == "cap" && args[1].Kind() == ast.LiteralKind {
		field, _ := args[1].AsLiteral().Value().(string)
		return field
	}
	return ""
}

// Unknown is deliberately not false: an interpolated value must not be rejected
// because it cannot be resolved at save time. The nonempty mode asks a separate
// question: can this field accept any supplied value under the current config?
// Only presence and comparisons with the empty string are known in that mode.
// Numeric patterns, arbitrary calls and step-dependent constraints stay unknown.
type assignmentEval struct {
	ctx      context.Context
	engine   *expr.Engine
	values   map[string]any
	symbols  map[string]bool
	nonempty string
	info     *ast.SourceInfo
}

func (e assignmentEval) boolean(node ast.Expr) (bool, bool) {
	if node.Kind() == ast.SelectKind && node.AsSelect().IsTestOnly() && e.symbols[capField(node)] {
		return true, e.nonempty == capField(node)
	}
	if node.Kind() == ast.CallKind {
		call := node.AsCall()
		args := call.Args()
		switch call.FunctionName() {
		case "_&&_", "_||_":
			return e.logical(call.FunctionName(), args)
		case "!_":
			v, known := e.boolean(args[0])
			return !v, known
		case "_?_:_":
			return e.conditional(args)
		case "_==_", "_!=_":
			if e.nonempty != "" && (e.symbolAndEmpty(args[0], args[1]) || e.symbolAndEmpty(args[1], args[0])) {
				return call.FunctionName() == "_!=_", true
			}
		}
	}
	if e.unknown(node) {
		return false, false
	}
	source, err := parser.Unparse(node, e.info)
	if err != nil {
		return false, false
	}
	program, err := e.engine.Compile(expr.Binding, source)
	if err != nil {
		return false, false
	}
	result, err := program.Eval(e.ctx, e.values)
	if err != nil {
		return false, false
	}
	value, ok := result.(bool)
	return value, ok
}
func (e assignmentEval) logical(op string, args []ast.Expr) (bool, bool) {
	allKnown := true
	for _, arg := range args {
		value, known := e.boolean(arg)
		if known && ((op == "_&&_" && !value) || (op == "_||_" && value)) {
			return value, true
		}
		allKnown = allKnown && known
	}
	return op == "_&&_", allKnown
}
func (e assignmentEval) symbolAndEmpty(value, empty ast.Expr) bool {
	if empty.Kind() != ast.LiteralKind || empty.AsLiteral().Value() != "" {
		return false
	}
	if e.nonempty == capField(value) {
		return true
	}
	// default(cap.field, '') is the package dialect's optional-value macro.
	if value.Kind() == ast.CallKind && value.AsCall().FunctionName() == "default" {
		args := value.AsCall().Args()
		return len(args) == 2 && e.nonempty == capField(args[0]) && args[1].Kind() == ast.LiteralKind && args[1].AsLiteral().Value() == ""
	}
	return false
}
func (e assignmentEval) unknown(node ast.Expr) bool {
	unknown := false
	ast.PreOrderVisit(node, ast.NewExprVisitor(func(x ast.Expr) {
		if e.symbols[capField(x)] || (x.Kind() == ast.IdentKind && (x.AsIdent() == "steps" || x.AsIdent() == "now")) {
			unknown = true
		}
	}))
	return unknown
}

func (e assignmentEval) conditional(args []ast.Expr) (bool, bool) {
	value, known := e.boolean(args[0])
	if known && value {
		return e.boolean(args[1])
	}
	if known {
		return e.boolean(args[2])
	}
	a, ak := e.boolean(args[1])
	b, bk := e.boolean(args[2])
	return a, ak && bk && a == b
}
