package dispatch

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/google/cel-go/common/ast"
	"gorm.io/gorm"
)

type AssignmentSupport struct {
	Status       string   `json:"status"`
	Requirements []string `json:"requirements"`
}
type AssignmentWarning struct {
	DeviceID     int64    `json:"deviceId"`
	DeviceName   string   `json:"deviceName"`
	Fields       []string `json:"fields"`
	Requirements []string `json:"requirements"`
	Message      string   `json:"message"`
}

func assignmentSupport(ctx context.Context, b pkgspec.Binding, config map[string]any, kind string) (map[string]AssignmentSupport, error) {
	checks, err := assignmentChecks(b)
	if err != nil {
		return nil, err
	}
	out := map[string]AssignmentSupport{}
	e := assignmentEval{ctx: ctx, engine: expr.New(expr.Options{}), values: map[string]any{"config": config, "cap": map[string]any{"type": kind}}, symbols: assignmentSymbols(checks)}
	for _, field := range assignmentFields {
		e.nonempty = field
		support := assignmentFieldSupport(e, checks, field)
		out[field] = support
	}
	return out, nil
}

func assignmentFieldSupport(e assignmentEval, checks []assignmentCheck, field string) AssignmentSupport {
	support := AssignmentSupport{Status: "supported", Requirements: []string{}}
	for _, check := range checks {
		if !slices.Contains(check.fields, field) {
			continue
		}
		e.info = check.info
		value, known := e.boolean(check.node)
		if known && value {
			continue
		}
		support.Requirements = append(support.Requirements, check.message)
		if known {
			support.Status = "unsupported"
		} else if support.Status != "unsupported" {
			support.Status = "constrained"
		}
	}
	return support
}
func assignmentMetadata(ctx context.Context, b pkgspec.Binding, config map[string]any, kinds []string) (map[string]map[string]AssignmentSupport, error) {
	out := map[string]map[string]AssignmentSupport{}
	for _, kind := range kinds {
		support, err := assignmentSupport(ctx, b, config, kind)
		if err != nil {
			return nil, err
		}
		out[kind] = support
	}
	return out, nil
}

func validateDeviceAssignment(ctx context.Context, d model.Device, p model.PackageRecord, r Rule, rendered map[string]any) ([]AssignmentWarning, error) {
	pkg, err := registry.Decode(p)
	if err != nil {
		return nil, err
	}
	config := map[string]any{}
	if err = json.Unmarshal([]byte(d.Config), &config); err != nil {
		return nil, err
	}
	for _, binding := range pkg.Bindings {
		if binding.Capability == "ticket.create" {
			return checkAssignment(ctx, d, binding, config, r, rendered)
		}
	}
	return nil, nil
}
func checkAssignment(ctx context.Context, d model.Device, b pkgspec.Binding, config map[string]any, r Rule, rendered map[string]any) ([]AssignmentWarning, error) {
	support, err := assignmentSupport(ctx, b, config, r.TicketType)
	if err != nil {
		return nil, err
	}
	templates := map[string]string{"assignment_group": r.Template.AssignmentGroup, "assignee": r.Template.Assignee, "title": r.Template.Title, "description": r.Template.Description, "category": r.Template.Category, "priority": r.Template.Priority}
	cap := map[string]any{"type": r.TicketType}
	symbols := map[string]bool{}
	for _, field := range []string{"assignment_group", "assignee", "title", "description", "category", "priority"} {
		value := templates[field]
		if value == "" {
			continue
		}
		if support[field].Status == "unsupported" {
			return nil, assignmentError(d, []string{field}, support[field].Requirements)
		}
		if interpolation.MatchString(value) {
			symbols[field] = true
		} else {
			cap[field] = value
		}
	}
	if r.Template.PriorityField != "" {
		symbols["priority"] = true
	}
	if rendered != nil {
		cap = maps.Clone(rendered)
		symbols = map[string]bool{}
	}
	checks, err := assignmentChecks(b)
	if err != nil {
		return nil, err
	}
	warnings := []AssignmentWarning{}
	e := assignmentEval{ctx: ctx, engine: expr.New(expr.Options{}), values: map[string]any{"config": config, "cap": cap}, symbols: symbols}
	for _, check := range checks {
		e.info = check.info
		value, known := e.boolean(check.node)
		if known && value {
			continue
		}
		if known {
			return nil, assignmentError(d, check.fields, []string{check.message})
		}
		warnings = append(warnings, AssignmentWarning{DeviceID: d.ID, DeviceName: d.Name, Fields: check.fields, Requirements: []string{check.message}, Message: "Assignment depends on interpolated values or runtime checks; verify the rendered values before dispatch / 指派依赖插值或运行期检查，请在派单前核对渲染值"})
	}
	return warnings, nil
}
func assignmentError(d model.Device, fields, requirements []string) error {
	return metastore.Error(400, "SF_PRECHECK_FAILED", fmt.Sprintf("Device %q (#%d), %s: %s. Leave blank for ITSM assignment where optional / 设备指派字段不符合约束；可选字段请留空，由 ITSM 自己分派", d.Name, d.ID, strings.Join(fields, ", "), strings.Join(requirements, "; ")))
}
func validateRuleAssignments(ctx context.Context, tx *gorm.DB, p *rbac.Principal, r Rule, rendered map[string]any) ([]AssignmentWarning, error) {
	devices, err := query.Select(tx, p.Scope, r.Target)
	if err != nil {
		return nil, err
	}
	packages, err := query.Packages(tx)
	if err != nil {
		return nil, err
	}
	warnings := []AssignmentWarning{}
	for _, d := range devices {
		found, err := validateDeviceAssignment(ctx, d, packages[d.PackageName+"@"+d.PackageVersion], r, rendered)
		if err != nil {
			return nil, err
		}
		warnings = append(warnings, found...)
	}
	return warnings, nil
}

// Metadata has no rule input yet. Treat every referenced input except the
// selected ticket type as unknown, so cross-field requirements cannot be
// mistaken for an unconditional lack of assignment support.
func assignmentSymbols(checks []assignmentCheck) map[string]bool {
	symbols := map[string]bool{}
	for _, check := range checks {
		ast.PreOrderVisit(check.node, ast.NewExprVisitor(func(node ast.Expr) {
			field := capField(node)
			if field != "" && field != "type" {
				symbols[field] = true
			}
		}))
	}
	return symbols
}
