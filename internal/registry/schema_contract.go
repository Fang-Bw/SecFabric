package registry

// schemaContract strips only display titles, without mutating imported bytes.
// It descends through schema keywords, never through const/enum/default or
// unknown extension data, where a key named "title" can affect the contract.
func schemaContract(value any) any {
	schema, ok := value.(map[string]any)
	if !ok || schema == nil {
		return value
	}
	out := make(map[string]any, len(schema))
	for key, child := range schema {
		if (key == "title" || key == "x-sf-title") && displayTitle(key, child) {
			continue
		}
		switch key {
		case "properties", "patternProperties", "$defs", "definitions", "dependentSchemas", "dependencies":
			out[key] = namedSchemaContracts(child)
		case "allOf", "anyOf", "oneOf", "prefixItems", "items":
			out[key] = childSchemaContracts(child)
		case "additionalProperties", "additionalItems", "unevaluatedProperties", "unevaluatedItems",
			"propertyNames", "contains", "not", "if", "then", "else", "contentSchema":
			out[key] = schemaContract(child)
		default:
			out[key] = child
		}
	}
	return out
}

func namedSchemaContracts(value any) any {
	children, ok := value.(map[string]any)
	if !ok || children == nil {
		return value
	}
	out := make(map[string]any, len(children))
	for name, child := range children {
		out[name] = schemaContract(child)
	}
	return out
}

func childSchemaContracts(value any) any {
	children, ok := value.([]any)
	if !ok {
		return schemaContract(value)
	}
	out := make([]any, len(children))
	for i, child := range children {
		out[i] = schemaContract(child)
	}
	return out
}

// Preserve non-display payloads in extension fields: JSON Schema references
// can target them, so an arbitrary object is not necessarily an annotation.
func displayTitle(key string, value any) bool {
	if key == "title" {
		_, ok := value.(string)
		return ok
	}
	localized, ok := value.(map[string]any)
	if !ok {
		return false
	}
	for language, title := range localized {
		if language != "en" && language != "zh" {
			return false
		}
		if _, ok := title.(string); !ok {
			return false
		}
	}
	return true
}
