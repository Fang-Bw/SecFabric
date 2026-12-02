package openapi

import (
	"fmt"
	"strings"

	"github.com/JimWen/secfabric/internal/convert"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/schema"
)

func (d document) schema(raw any) (pkgspec.Schema, error) {
	value, err := d.schemaValue(raw, map[string]bool{}, 0)
	if err != nil {
		return nil, err
	}
	result, ok := value.(map[string]any)
	if !ok {
		if value == true {
			return pkgspec.Schema{}, nil
		}
		return pkgspec.Schema{"not": map[string]any{}}, nil
	}
	if _, err = schema.Compile(result); err != nil {
		return nil, unsupported(convert.Schema, "JSON Schema cannot be compiled offline")
	}
	return result, nil
}

func (d document) schemaValue(raw any, stack map[string]bool, depth int) (any, error) {
	if depth > 64 {
		return nil, unsupported(convert.Schema, "schema recursion exceeds conversion limit")
	}
	if raw == nil {
		return map[string]any{}, nil
	}
	value, ok := raw.(map[string]any)
	if !ok {
		return raw, nil
	}
	if ref := str(value, "$ref"); ref != "" {
		if stack[ref] {
			return nil, unsupported(convert.Schema, "recursive local schema requires manual conversion")
		}
		stack[ref] = true
		defer delete(stack, ref)
		resolved, err := d.pointer(ref)
		if err != nil {
			return nil, err
		}
		target, err := d.schemaValue(resolved, stack, depth+1)
		if err != nil {
			return nil, err
		}
		if len(value) == 1 || strings.HasPrefix(str(d, "openapi"), "3.0.") {
			return target, nil
		}
		siblings := mergeReference(map[string]any{}, value)
		constraints, err := d.schemaValue(siblings, stack, depth+1)
		if err != nil {
			return nil, err
		}
		return map[string]any{"allOf": []any{target, constraints}}, nil
	}
	out := map[string]any{}
	for key, item := range value {
		converted, err := d.schemaKeyword(key, item, stack, depth)
		if err != nil {
			return nil, err
		}
		out[key] = converted
	}
	if strings.HasPrefix(str(d, "openapi"), "3.0.") {
		normalize30(out)
	}
	return out, nil
}

func (d document) schemaKeyword(key string, value any, stack map[string]bool, depth int) (any, error) {
	switch key {
	case "properties", "patternProperties", "$defs", "definitions", "dependentSchemas":
		return d.schemaMap(value, stack, depth)

	case "items", "additionalProperties", "unevaluatedProperties", "contains", "not", "if", "then", "else", "propertyNames":
		return d.schemaValue(value, stack, depth+1)
	case "allOf", "anyOf", "oneOf", "prefixItems":
		return d.schemaList(value, stack, depth)

	case "$dynamicRef", "$recursiveRef":
		return nil, unsupported(convert.Schema, "dynamic schema references require manual conversion")
	default:
		return value, nil
	}
}

func (d document) schemaMap(value any, stack map[string]bool, depth int) (any, error) {
	object, ok := value.(map[string]any)
	if !ok {
		return nil, unsupported(convert.Schema, "schema keyword must be an object")
	}
	out := map[string]any{}
	for key, item := range object {
		converted, err := d.schemaValue(item, stack, depth+1)
		if err != nil {
			return nil, err
		}
		out[key] = converted
	}
	return out, nil
}
func (d document) schemaList(value any, stack map[string]bool, depth int) (any, error) {
	list, ok := value.([]any)
	if !ok {
		return nil, unsupported(convert.Schema, "schema keyword must be an array")
	}
	out := make([]any, len(list))
	for i, item := range list {
		converted, err := d.schemaValue(item, stack, depth+1)
		if err != nil {
			return nil, err
		}
		out[i] = converted
	}
	return out, nil
}

func normalize30(out map[string]any) {
	for _, pair := range [][2]string{{"exclusiveMinimum", "minimum"}, {"exclusiveMaximum", "maximum"}} {
		flag, ok := out[pair[0]].(bool)
		if !ok {
			continue
		}
		delete(out, pair[0])
		boundary, exists := out[pair[1]]
		if flag && exists {
			out[pair[0]] = boundary
			delete(out, pair[1])
		}
	}
	nullable := boolean(out, "nullable")
	delete(out, "nullable")
	if nullable {
		if typ, ok := out["type"].(string); ok {
			out["type"] = []any{typ, "null"}
		}
	}
}

// sample returns only values checked against the complete converted schema. It
// never strips constraints to manufacture a passing generated case.
func sample(spec pkgspec.Schema) (any, error) {
	compiled, err := schema.Compile(spec)
	if err != nil {
		return nil, err
	}
	choices := []any{}
	for _, key := range []string{"example", "default", "const"} {
		if v, ok := spec[key]; ok {
			choices = append(choices, v)
		}
	}
	choices = append(choices, arr(spec, "examples")...)
	choices = append(choices, arr(spec, "enum")...)
	value, buildErr := buildSample(spec, 0)
	if buildErr == nil {
		choices = append(choices, value)
	}
	for _, choice := range choices {
		if compiled.Validate(choice) == nil {
			return choice, nil
		}
	}
	return nil, unsupported(convert.Schema, "no valid deterministic request example; supply an example/default or refine the schema")
}

func buildSample(s pkgspec.Schema, depth int) (any, error) {
	if depth > 64 {
		return nil, fmt.Errorf("sample depth exceeded")
	}
	for _, key := range []string{"const", "example", "default"} {
		if value, ok := s[key]; ok {
			return value, nil
		}
	}
	for _, key := range []string{"examples", "enum"} {
		if values := arr(s, key); len(values) > 0 {
			return values[0], nil
		}
	}
	for _, keyword := range []string{"oneOf", "anyOf", "allOf"} {
		if branches := arr(s, keyword); len(branches) > 0 {
			return branchSample(s, branches, depth)
		}
	}

	typ := str(s, "type")
	if types := arr(s, "type"); len(types) > 0 {
		typ, _ = types[0].(string)
	}
	if typ == "" && obj(s, "properties") != nil {
		typ = "object"
	}
	switch typ {
	case "object":
		return objectSample(s, depth)
	case "array":
		return arraySample(s, depth)

	case "integer", "number":
		value := float64(1)
		if n, ok := s["minimum"].(float64); ok {
			value = n
		}
		if n, ok := s["exclusiveMinimum"].(float64); ok {
			value = n + 1
		}
		if n, ok := s["maximum"].(float64); ok && value > n {
			value = n
		}
		return value, nil
	case "boolean":
		return true, nil
	case "null":
		return nil, nil
	case "string":
		return stringSample(s), nil
	default:
		return map[string]any{}, nil
	}
}

func objectSample(s pkgspec.Schema, depth int) (any, error) {
	out := map[string]any{}
	for _, key := range keys(obj(s, "properties")) {
		property, ok := obj(s, "properties")[key].(map[string]any)
		if !ok {
			property = map[string]any{}
		}
		value, err := buildSample(property, depth+1)
		if err != nil {
			return nil, err
		}
		out[key] = value
	}

	return out, nil
}

func stringSample(s pkgspec.Schema) string {
	switch str(s, "format") {
	case "uri", "url":
		return "https://example.invalid"
	case "ipv4", "sf-ip-or-cidr":
		return "192.0.2.1"
	case "ipv6":
		return "2001:db8::1"
	case "hostname":
		return "example.invalid"
	case "email":
		return "fake@example.invalid"
	case "uuid":
		return "00000000-0000-4000-8000-000000000001"
	case "date":
		return "2026-01-01"
	case "date-time":
		return "2026-01-01T00:00:00Z"
	}
	count := 4
	if n, ok := s["minLength"].(float64); ok && n > 4 {
		count = int(n)
	}
	if n, ok := s["maxLength"].(float64); ok && n < float64(count) {
		count = int(n)
	}
	if count > 1024 {
		count = 1024
	}
	return strings.Repeat("x", count)
}

func branchSample(spec pkgspec.Schema, branches []any, depth int) (any, error) {
	compiled, err := schema.Compile(spec)
	if err != nil {
		return nil, err
	}
	candidates := []any{}
	merged := map[string]any{}
	for _, branch := range branches {
		if branch == false {
			continue
		}
		object, ok := branch.(map[string]any)
		if !ok {
			object = map[string]any{}
		}
		candidate, err := buildSample(object, depth+1)
		if err != nil {
			continue
		}
		candidates = append(candidates, candidate)
		if values, ok := candidate.(map[string]any); ok {
			mergeSample(merged, values)
		}
	}
	candidates = append(candidates, merged)
	for _, candidate := range candidates {
		if compiled.Validate(candidate) == nil {
			return candidate, nil
		}
	}
	return nil, unsupported(convert.Schema, "schema branches need an explicit example")
}

func arraySample(s pkgspec.Schema, depth int) (any, error) {
	count := 1
	if n, ok := s["minItems"].(float64); ok && n > 1 {
		count = int(n)
	}
	if count > 20 {
		return nil, fmt.Errorf("sample array too large")
	}
	if s["maxItems"] == float64(0) {
		count = 0
	}
	items, ok := s["items"].(map[string]any)
	if !ok {
		items = map[string]any{}
	}
	list := make([]any, count)
	for i := range list {
		value, err := buildSample(items, depth+1)
		if err != nil {
			return nil, err
		}
		list[i] = value
	}
	return list, nil
}

func mergeSample(target, source map[string]any) {
	for key, value := range source {
		target[key] = value
	}
}
