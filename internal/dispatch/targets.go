package dispatch

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/common/ast"
	"github.com/google/cel-go/parser"
	"gorm.io/gorm"
)

var ticketTypes = []string{"incident", "service_request", "change", "problem", "task"}

func (s *Service) ListTargets(ctx context.Context, page, pageSize int) (metastore.Page[TargetDevice], error) {
	items := []TargetDevice{}
	err := s.auth.WithActor(ctx, rbac.DispatchRead, false, func(tx *gorm.DB, p *rbac.Principal) error {
		var err error
		items, err = targetMetadata(ctx, tx, p.Scope, query.Selector{})
		return err
	})
	if err != nil {
		return metastore.Page[TargetDevice]{}, err
	}
	return metastore.Paginate(items, page, pageSize)
}

func targetMetadata(ctx context.Context, tx *gorm.DB, scope rbac.Scope, selector query.Selector) ([]TargetDevice, error) {
	devices, err := query.Select(tx, scope, selector)
	if err != nil {
		return nil, err
	}
	packages, err := query.Packages(tx)
	if err != nil {
		return nil, err
	}
	items := []TargetDevice{}
	for _, d := range devices {
		pkg, ok := packages[d.PackageName+"@"+d.PackageVersion]
		if !ok {
			continue
		}
		item, err := deviceCapabilities(ctx, d, pkg)
		if err != nil {
			return nil, err
		}
		if len(item.Capabilities) > 0 {
			items = append(items, item)
		}
	}
	return items, nil
}

func deviceCapabilities(ctx context.Context, d model.Device, p model.PackageRecord) (TargetDevice, error) {
	out := TargetDevice{Assignment: map[string]map[string]AssignmentSupport{}, ID: d.ID, Name: d.Name, Vendor: p.Vendor, Labels: map[string]string{}, Capabilities: []string{}, TicketTypes: []string{}}
	if err := json.Unmarshal([]byte(d.Labels), &out.Labels); err != nil {
		return out, err
	}
	pkg, err := registry.Decode(p)
	if err != nil {
		return out, err
	}
	config := map[string]any{}
	if err = json.Unmarshal([]byte(d.Config), &config); err != nil {
		return out, err
	}
	for _, binding := range pkg.Bindings {
		if binding.Capability != "ticket.create" && binding.Capability != "asset.lookup" {
			continue
		}
		out.Capabilities = append(out.Capabilities, binding.Capability)
		if binding.Capability == "ticket.create" {
			out.TicketTypes, err = supportedTicketTypes(ctx, binding, config)
			if err == nil {
				out.Assignment, err = assignmentMetadata(ctx, binding, config, out.TicketTypes)
			}
		}
		if err != nil {
			return out, err
		}
	}
	return out, nil
}

var (
	ticketParseEnv   = sync.OnceValues(func() (*cel.Env, error) { return cel.NewEnv(cel.EnableMacroCallTracking()) })
	ticketExprEngine = expr.New(expr.Options{})
)

// Only type constraints determine type availability. Assignment constraints are
// analyzed separately; all checks still run in the governed change precheck.
// Inspect CEL syntax, not vendor names or text fragments in expressions.
func typeConstraint(source string) bool {
	env, err := ticketParseEnv()
	if err != nil {
		return false
	}
	tree, issues := env.Parse(source)
	if issues.Err() != nil {
		return false
	}
	capRefs, typeRefs, configRefs, stepRefs := 0, 0, 0, 0
	ast.PreOrderVisit(tree.NativeRep().Expr(), ast.NewExprVisitor(func(x ast.Expr) {
		if x.Kind() == ast.IdentKind && x.AsIdent() == "cap" {
			capRefs++
		}
		if x.Kind() == ast.IdentKind && x.AsIdent() == "config" {
			configRefs++
		}
		if x.Kind() == ast.IdentKind && x.AsIdent() == "steps" {
			stepRefs++
		}
		if x.Kind() == ast.SelectKind {
			sel := x.AsSelect()
			if sel.Operand().Kind() == ast.IdentKind && sel.Operand().AsIdent() == "cap" && sel.FieldName() == "type" {
				typeRefs++
			}
		}
		if x.Kind() == ast.CallKind {
			call := x.AsCall()
			args := call.Args()
			if call.FunctionName() == "_[_]" && len(args) == 2 && args[0].Kind() == ast.IdentKind && args[0].AsIdent() == "cap" && args[1].Kind() == ast.LiteralKind && args[1].AsLiteral().Value() == "type" {
				typeRefs++
			}
		}
	}))
	return (typeRefs > 0 || configRefs > 0) && capRefs == typeRefs && stepRefs == 0
}
func supportedTicketTypes(ctx context.Context, b pkgspec.Binding, config map[string]any) ([]string, error) {
	engine := ticketExprEngine
	programs := []*expr.Program{}
	for _, check := range b.Precheck {
		sources, err := staticTicketChecks(check.Expr)
		if err != nil {
			return nil, err
		}
		for _, source := range sources {
			program, err := engine.Compile(expr.Binding, source)
			if err != nil {
				return nil, auth.Invalid("Ticket type constraint is invalid")
			}
			programs = append(programs, program)
		}
	}
	supported := []string{}
	for _, kind := range ticketTypes {
		if acceptsTicketType(ctx, programs, config, kind) {
			supported = append(supported, kind)
		}
	}
	return supported, nil
}

// A conjunction can mix static type/config checks with request-only checks.
// Every conjunct remains necessary; extracting it cannot widen type support.
func staticTicketChecks(source string) ([]string, error) {
	env, err := ticketParseEnv()
	if err != nil {
		return nil, err
	}
	tree, issues := env.Parse(source)
	if issues.Err() != nil {
		return nil, auth.Invalid("Ticket type constraint is invalid")
	}
	result := []string{}
	for _, node := range conjunctions(tree.NativeRep().Expr()) {
		text, err := parser.Unparse(node, tree.NativeRep().SourceInfo())
		if err != nil {
			return nil, auth.Invalid("Ticket type constraint is invalid")
		}
		if typeConstraint(text) {
			result = append(result, text)
		}
	}
	return result, nil
}
func conjunctions(node ast.Expr) []ast.Expr {
	if node.Kind() != ast.CallKind || node.AsCall().FunctionName() != "_&&_" {
		return []ast.Expr{node}
	}
	out := []ast.Expr{}
	for _, arg := range node.AsCall().Args() {
		out = append(out, conjunctions(arg)...)
	}
	return out
}
func acceptsTicketType(ctx context.Context, programs []*expr.Program, config map[string]any, kind string) bool {
	for _, program := range programs {
		result, err := program.Eval(ctx, map[string]any{"config": config, "cap": map[string]any{"type": kind}})
		if err != nil || result != true {
			return false
		}
	}
	return true
}
func validateRuleTargets(ctx context.Context, tx *gorm.DB, p *rbac.Principal, r Rule) ([]model.Device, error) {
	devices, err := query.Select(tx, p.Scope, r.Target)
	if err != nil {
		return nil, err
	}
	packages, err := query.Packages(tx)
	if err != nil {
		return nil, err
	}
	if len(devices) == 0 {
		return nil, metastore.Error(400, "SF_CAPABILITY_UNSUPPORTED", "No available ITSM devices match this rule")
	}
	for _, d := range devices {
		item, err := deviceCapabilities(ctx, d, packages[d.PackageName+"@"+d.PackageVersion])
		if err != nil {
			return nil, err
		}
		if !slices.Contains(item.Capabilities, "ticket.create") || !slices.Contains(item.TicketTypes, r.TicketType) {
			return nil, metastore.Error(400, "SF_CAPABILITY_UNSUPPORTED", fmt.Sprintf("Device %q does not support ticket.create for ticket type %q", d.Name, r.TicketType))
		}
	}
	return devices, nil
}
func (s *Service) ticketDevices(ctx context.Context, r Rule) ([]model.Device, error) {
	var devices []model.Device
	err := s.withDispatcher(ctx, func(tx *gorm.DB, p *rbac.Principal) error {
		var err error
		devices, err = validateRuleTargets(ctx, tx, p, r)
		return err
	})
	return devices, err
}
