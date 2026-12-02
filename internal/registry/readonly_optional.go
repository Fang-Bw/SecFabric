package registry

import (
	"github.com/JimWen/secfabric/internal/capability"
	"sort"
)

// optionalReadonlyDefinitions allows a package to add optional scalar selectors
// without invalidating its installed releases. Different packages still reserve
// exact contracts. Mutation, output and existing input contracts never change.
func optionalReadonlyDefinitions(incoming, existing []capability.Definition) bool {
	byID := map[string]capability.Definition{}
	for _, d := range existing {
		byID[d.ID] = d
	}
	for _, d := range incoming {
		previous, exists := byID[d.ID]
		if !exists {
			continue
		}
		if !definitionsConflict([]capability.Definition{d}, []capability.Definition{previous}) {
			continue
		}
		if d.Kind != "readonly" || previous.Kind != "readonly" || d.Risk != previous.Risk || !sameSchema(d.Output, previous.Output) {
			return false
		}
		if _, ok := optionalInputUnion(d.Input, previous.Input); !ok {
			return false
		}
	}
	return true
}

// The conservative subset excludes references, conditionals, defaults and
// container fields, and requires closed input objects. They can couple a new field to the old validation/default
// behavior. The property union is used only for public discovery;
// execution still validates the selected device's own immutable package schema.
func optionalInputUnion(a, b map[string]any) (map[string]any, bool) {
	left, ok := optionalInputRoot(a)
	if !ok {
		return nil, false
	}
	right, ok := optionalInputRoot(b)
	if !ok || !sameSchema(left, right) {
		return nil, false
	}
	ap, ok := a["properties"].(map[string]any)
	if !ok {
		return nil, false
	}
	bp, ok := b["properties"].(map[string]any)
	if !ok || !optionalPropertiesCompatible(ap, bp, a["required"]) || !optionalPropertiesCompatible(bp, ap, b["required"]) {
		return nil, false
	}
	props := make(map[string]any, len(ap)+len(bp))
	for k, v := range ap {
		props[k] = v
	}
	for k, v := range bp {
		props[k] = v
	}
	out := make(map[string]any, len(a))
	for k, v := range a {
		out[k] = v
	}
	out["properties"] = props
	order, _ := displayOrder(a["x-sf-order"])
	seen := map[string]bool{}
	for _, name := range order {
		seen[name] = true
	}
	added := []string{}
	for name := range props {
		if !seen[name] {
			added = append(added, name)
		}
	}
	sort.Strings(added)
	order = append(order, added...)
	out["x-sf-order"] = order
	return out, true
}

func optionalInputRoot(input map[string]any) (map[string]any, bool) {
	if input["type"] != "object" || input["additionalProperties"] != false || containsSchemaReference(input) {
		return nil, false
	}
	if _, ok := displayOrder(input["x-sf-order"]); !ok {
		return nil, false
	}
	contract := schemaContract(input).(map[string]any)
	out := map[string]any{}
	for k, v := range contract {
		switch k {
		case "properties", "x-sf-order":
		case "type", "required", "additionalProperties":
			out[k] = v
		default:
			return nil, false
		}
	}
	return out, true
}

// Existing references can point into properties, so adding a property can
// change validation of an unchanged field. Exclude references throughout the
// input instead of inspecting only the added fields.
func containsSchemaReference(value any) bool {
	switch value := value.(type) {
	case map[string]any:
		for key, item := range value {
			if key == "$ref" || key == "$dynamicRef" || key == "$recursiveRef" || containsSchemaReference(item) {
				return true
			}
		}
	case []any:
		for _, item := range value {
			if containsSchemaReference(item) {
				return true
			}
		}
	}
	return false
}

func optionalPropertiesCompatible(a, b map[string]any, required any) bool {
	for name, value := range a {
		if previous, exists := b[name]; exists {
			if !sameJSONContract(schemaContract(value), schemaContract(previous)) {
				return false
			}
			continue
		}
		if requiredProperty(required, name) || !optionalScalar(value) {
			return false
		}
	}
	return true
}
func requiredProperty(required any, name string) bool {
	names, _ := required.([]any)
	for _, value := range names {
		if value == name {
			return true
		}
	}
	return false
}
func optionalScalar(value any) bool {
	property, ok := schemaContract(value).(map[string]any)
	if !ok {
		return false
	}
	switch property["type"] {
	case "string", "integer", "number", "boolean":
	default:
		return false
	}
	for key := range property {
		switch key {
		case "type", "enum", "const", "format", "pattern", "minLength", "maxLength", "minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum", "multipleOf":
		default:
			return false
		}
	}
	return true
}

// A non-display annotation payload must remain an exact contract, since a
// JSON Schema reference could otherwise give that payload validation meaning.
func displayOrder(value any) ([]string, bool) {
	if value == nil {
		return nil, true
	}
	if names, ok := value.([]string); ok {
		return append([]string{}, names...), true
	}
	values, ok := value.([]any)
	if !ok {
		return nil, false
	}
	names := make([]string, 0, len(values))
	for _, item := range values {
		name, ok := item.(string)
		if !ok {
			return nil, false
		}
		names = append(names, name)
	}
	return names, true
}
