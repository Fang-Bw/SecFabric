package pkgspec

import (
	"fmt"
	"reflect"

	"github.com/JimWen/secfabric/internal/expr"
)

const MaxCompositionSteps = 16
const MaxCompositionRows = 5000

// CheckComposition is also enforced at runtime for callers constructing packages
// directly. No nested operation can introduce recursion or bypass readonly checks.
func CheckComposition(p *Package, operation Operation) error {
	c := operation.Compose
	if c == nil || operation.Kind != "readonly" || (operation.Risk != "" && operation.Risk != "L0") {
		return fmt.Errorf("composition requires a readonly L0 operation")
	}
	if len(c.Steps) == 0 || len(c.Steps) > MaxCompositionSteps || c.Items == "" {
		return fmt.Errorf("composition requires items and 1 to %d steps", MaxCompositionSteps)
	}
	if !reflect.DeepEqual(operation.Request, Request{}) || !reflect.DeepEqual(operation.Response, Response{}) || operation.Pagination != nil || operation.Auth != "" {
		return fmt.Errorf("composition cannot also declare request, response, pagination or auth")
	}
	seen := map[string]bool{}
	for _, step := range c.Steps {
		if step.ID == "" || seen[step.ID] {
			return fmt.Errorf("composition step ids must be nonempty and unique")
		}
		seen[step.ID] = true
		child, ok := p.Operation(step.Operation)
		if !ok || child.Kind != "readonly" || (child.Risk != "" && child.Risk != "L0") || child.Compose != nil || p.IsHidden(step.Operation) {
			return fmt.Errorf("composition steps must reference visible, non-composed readonly operations")
		}
	}
	return nil
}

func (v *validator) composition(operation Operation, path string) {
	if err := CheckComposition(v.p, operation); err != nil {
		v.issue(operation.File, path+".compose", "composition", err.Error())
	}
	for _, step := range operation.Compose.Steps {
		v.value(operation.File, path+".compose.steps.input", step.Input, expr.Binding, false)
		v.expression(operation.File, path+".compose.steps.skipIf", step.SkipIf, expr.Binding)
	}
	v.expression(operation.File, path+".compose.items", operation.Compose.Items, expr.Binding)
}
