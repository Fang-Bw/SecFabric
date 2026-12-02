package capability

import (
	"fmt"
	"slices"
	"strings"
)

// Target is a concrete input value, never a field-name convention. Opaque
// identifiers cannot be compared with network protection entries.
type Target struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

type TargetField struct {
	Kind  string
	Path  []string
	Array bool
}

// TargetFields validates the annotation contract and resolves property paths.
// An empty path segment denotes each item of an array of objects. Target
// annotations in schema composition or references are intentionally rejected:
// v1 requires explicit properties/items so every annotation has one input path.
func TargetFields(input map[string]any) ([]TargetField, error) {
	fields := []TargetField{}
	err := targetFields(input, nil, "input", &fields)
	return fields, err
}

func targetFields(spec map[string]any, path []string, location string, fields *[]TargetField) error {
	if kind, exists := spec["x-sf-target"]; exists {
		name, ok := kind.(string)
		if !ok || !slices.Contains([]string{"ip", "cidr", "ip-or-cidr", "domain", "host", "opaque"}, name) {
			return fmt.Errorf("%s.x-sf-target: invalid target kind", location)
		}
		item, _ := spec["items"].(map[string]any)
		array := spec["type"] == "array" && item["type"] == "string"
		if len(path) == 0 || spec["type"] != "string" && !array {
			return fmt.Errorf("%s: target must be a string or string array property", location)
		}
		*fields = append(*fields, TargetField{name, slices.Clone(path), array})
	}
	properties, _ := spec["properties"].(map[string]any)
	keys := make([]string, 0, len(properties))
	for key := range properties {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		child, _ := properties[key].(map[string]any)
		if err := targetFields(child, append(slices.Clone(path), key), location+".properties."+key, fields); err != nil {
			return err
		}
	}
	if item, ok := spec["items"].(map[string]any); ok {
		if err := targetFields(item, append(slices.Clone(path), ""), location+".items", fields); err != nil {
			return err
		}
	}
	for key, value := range spec {
		if key != "properties" && key != "items" && key != "x-sf-target" && schemaAnnotation(value) {
			return fmt.Errorf("%s.%s: x-sf-target requires explicit properties/items paths", location, key)
		}
	}
	return nil
}

func schemaAnnotation(value any) bool {
	switch value := value.(type) {
	case map[string]any:
		if _, ok := value["x-sf-target"]; ok {
			return true
		}
		for _, child := range value {
			if schemaAnnotation(child) {
				return true
			}
		}
	case []any:
		for _, child := range value {
			if schemaAnnotation(child) {
				return true
			}
		}
	}
	return false
}

// MapTargets visits and normalizes every present annotated string in input.
// Callers own input; schema defaults and a JSON copy must be applied beforehand.
func MapTargets(inputSchema, input map[string]any, normalize func(string, string) (string, error)) ([]Target, error) {
	fields, err := TargetFields(inputSchema)
	if err != nil {
		return nil, err
	}
	result := []Target{}
	for _, field := range fields {
		if _, err := field.mapValue(input, field.Path, normalize, &result); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func (f TargetField) mapValue(value any, path []string, normalize func(string, string) (string, error), targets *[]Target) (any, error) {
	if len(path) == 0 {
		return f.mapTarget(value, normalize, targets)
	}
	if path[0] == "" {
		list, ok := value.([]any)
		if !ok {
			return value, fmt.Errorf("target container must be an array")
		}
		for i, item := range list {
			next, err := f.mapValue(item, path[1:], normalize, targets)
			if err != nil {
				return nil, err
			}
			list[i] = next
		}
		return list, nil
	}
	object, ok := value.(map[string]any)
	if !ok {
		return value, fmt.Errorf("target container must be an object")
	}
	child, present := object[path[0]]
	if !present {
		return value, nil
	}
	next, err := f.mapValue(child, path[1:], normalize, targets)
	if err == nil {
		object[path[0]] = next
	}
	return value, err
}

func (f TargetField) mapTarget(value any, normalize func(string, string) (string, error), targets *[]Target) (any, error) {
	if f.Array {
		list, ok := value.([]any)
		if !ok {
			return nil, fmt.Errorf("target must be a string array")
		}
		scalar := f
		scalar.Array = false
		for i, item := range list {
			next, err := scalar.mapTarget(item, normalize, targets)
			if err != nil {
				return nil, err
			}
			list[i] = next
		}
		return list, nil
	}
	text, ok := value.(string)
	if !ok || strings.TrimSpace(text) == "" {
		return nil, fmt.Errorf("target must be a nonempty string")
	}
	var err error
	if normalize != nil {
		text, err = normalize(f.Kind, text)
	}
	if err == nil {
		*targets = append(*targets, Target{f.Kind, text})
	}
	return text, err
}
