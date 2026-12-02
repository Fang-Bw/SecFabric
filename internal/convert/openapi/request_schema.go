package openapi

import (
	"github.com/JimWen/secfabric/internal/convert"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/schema"
)

// requestSchema projects OpenAPI's directional annotations into the schema
// enforced on requests. The independently converted response schema is retained.
func requestSchema(source pkgspec.Schema) (pkgspec.Schema, error) {
	result := map[string]any{}
	for key, value := range source {
		result[key] = value
	}
	properties := obj(source, "properties")
	removed := map[string]bool{}
	projected := map[string]any{}
	for name, value := range properties {
		property, _ := value.(map[string]any)
		if boolean(property, "readOnly") {
			removed[name] = true
			continue
		}
		converted, err := projectRequestChild(value)
		if err != nil {
			return nil, err
		}
		projected[name] = converted
	}
	if properties != nil {
		result["properties"] = projected
	}
	if source["required"] != nil {
		result["required"] = requestRequired(arr(source, "required"), removed)
	}
	if err := projectRequestChildren(result); err != nil {
		return nil, err
	}
	if len(removed) > 0 && (source["const"] != nil || source["enum"] != nil) {
		return nil, unsupported(convert.Schema, "readOnly properties with object const/enum need manual request projection")
	}
	for _, key := range []string{"example", "default"} {
		if value, exists := source[key]; exists {
			result[key] = requestExample(value, source)
		}
	}
	if examples := arr(source, "examples"); examples != nil {
		out := make([]any, len(examples))
		for i, value := range examples {
			out[i] = requestExample(value, source)
		}
		result["examples"] = out
	}
	return result, nil
}

func projectRequestChildren(spec pkgspec.Schema) error {
	for _, key := range []string{"items", "additionalProperties", "unevaluatedProperties", "contains", "not", "if", "then", "else"} {
		value, exists := spec[key]
		if !exists {
			continue
		}
		projected, err := projectRequestChild(value)
		if err != nil {
			return err
		}
		spec[key] = projected
	}

	for _, key := range []string{"allOf", "anyOf", "oneOf", "prefixItems"} {
		if hasDirectionalProperty(spec[key]) {
			return unsupported(convert.Schema, "readOnly properties inside composed schemas need manual request projection")
		}
	}
	return nil
}
func projectRequestChild(value any) (any, error) {
	object, ok := value.(map[string]any)
	if !ok {
		return value, nil
	}
	return requestSchema(object)
}
func requestRequired(values []any, removed map[string]bool) []any {
	result := []any{}
	for _, value := range values {
		name, _ := value.(string)
		if !removed[name] {
			result = append(result, value)
		}
	}
	return result
}

func requestExample(value any, spec pkgspec.Schema) any {
	switch typed := value.(type) {
	case map[string]any:
		return requestObjectExample(typed, spec)
	case []any:
		result := make([]any, len(typed))
		for i, item := range typed {
			result[i] = requestExample(item, obj(spec, "items"))
		}
		return result
	default:
		return value
	}
}
func requestObjectExample(value map[string]any, spec pkgspec.Schema) any {
	result := map[string]any{}
	for key, item := range value {
		property := obj(obj(spec, "properties"), key)
		if boolean(property, "readOnly") {
			continue
		}
		result[key] = requestExample(item, property)
	}
	return result
}

func hasDirectionalProperty(value any) bool {
	switch typed := value.(type) {
	case map[string]any:
		return directionalObject(typed)
	case []any:
		return directionalList(typed)
	}
	return false
}
func directionalObject(value map[string]any) bool {
	if boolean(value, "readOnly") {
		return true
	}
	for key, item := range value {
		if key == "example" || key == "examples" || key == "default" || key == "enum" || key == "const" {
			continue
		}
		if hasDirectionalProperty(item) {
			return true
		}
	}
	return false
}

func ensureJSONBodyRepresentable(spec pkgspec.Schema) error {
	compiled, err := schema.Compile(spec)
	if err != nil {
		return err
	}
	if compiled.Validate(nil) == nil {
		return unsupported(convert.Body, "JSON null body cannot be distinguished from an absent HTTP body by the SFP v1 executor")
	}
	return nil
}

func directionalList(values []any) bool {
	for _, value := range values {
		if hasDirectionalProperty(value) {
			return true
		}
	}
	return false
}
