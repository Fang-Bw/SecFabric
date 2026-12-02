package openapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/JimWen/secfabric/internal/convert"
	"github.com/getkin/kin-openapi/openapi3"
	"sigs.k8s.io/yaml"
)

type document map[string]any

func parse(ctx context.Context, data []byte) (document, *openapi3.T, error) {
	raw, err := yaml.YAMLToJSONStrict(data)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid OpenAPI YAML or JSON")
	}
	var doc document
	if err = json.Unmarshal(raw, &doc); err != nil {
		return nil, nil, fmt.Errorf("OpenAPI document must be an object")
	}
	version := str(doc, "openapi")
	if !strings.HasPrefix(version, "3.0.") && !strings.HasPrefix(version, "3.1.") {
		return nil, nil, fmt.Errorf("only OpenAPI 3.0 and 3.1 documents are supported")
	}
	if err = checkRefs(doc, 0); err != nil {
		return nil, nil, err
	}
	// kin-openapi's Go-1.24-compatible release parses the operation envelope.
	// JSON Schema is preserved and converted from the original document because
	// 3.1 keywords (e.g. numeric exclusiveMinimum) are outside its 3.0 schema model.
	envelope := envelopeValue(doc, "")
	encoded, err := json.Marshal(envelope)
	if err != nil {
		return nil, nil, err
	}
	loader := openapi3.NewLoader()
	loader.Context = ctx
	loader.IsExternalRefsAllowed = false
	loader.ReadFromURIFunc = func(*openapi3.Loader, *url.URL) ([]byte, error) {
		return nil, fmt.Errorf("external references are forbidden")
	}
	parsed, err := loader.LoadFromData(encoded)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid OpenAPI operation envelope: %w", err)
	}
	return doc, parsed, nil
}

func envelopeValue(v any, key string) any {
	if key == "schema" || key == "schemas" {
		return map[string]any{}
	}
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, value := range x {
			out[k] = envelopeValue(value, k)
		}
		return out
	case document:
		return envelopeValue(map[string]any(x), key)
	case []any:
		out := make([]any, len(x))
		for i, value := range x {
			out[i] = envelopeValue(value, "")
		}
		return out
	default:
		return v
	}
}

func checkRefs(v any, depth int) error {
	if depth > 128 {
		return fmt.Errorf("OpenAPI nesting exceeds limit")
	}
	switch x := v.(type) {
	case document:
		return checkRefs(map[string]any(x), depth)
	case map[string]any:
		return checkObjectRefs(x, depth)
	case []any:
		return checkListRefs(x, depth)

	}
	return nil
}

func checkObjectRefs(object map[string]any, depth int) error {
	for key, value := range object {
		if key == "$ref" && !localReference(value) {
			return fmt.Errorf("external or non-pointer references are forbidden")
		}
		if err := checkRefs(value, depth+1); err != nil {
			return err
		}
	}
	return nil
}
func checkListRefs(list []any, depth int) error {
	for _, value := range list {
		if err := checkRefs(value, depth+1); err != nil {
			return err
		}
	}
	return nil
}

func (d document) resolve(value map[string]any) (map[string]any, error) {
	seen := map[string]bool{}
	for str(value, "$ref") != "" {
		ref := str(value, "$ref")
		if seen[ref] {
			return nil, fmt.Errorf("cyclic reference requires manual schema work")
		}
		seen[ref] = true
		resolved, err := d.pointer(ref)
		if err != nil {
			return nil, err
		}
		merged := mergeReference(resolved, value)
		value = merged
	}
	return value, nil
}

func (d document) pointer(ref string) (map[string]any, error) {
	var value any = map[string]any(d)
	for _, part := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
		object, ok := value.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("unresolved local reference")
		}
		value = object[strings.NewReplacer("~1", "/", "~0", "~").Replace(part)]
	}
	result, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("unresolved local reference")
	}
	return result, nil
}

func obj(m map[string]any, key string) map[string]any { v, _ := m[key].(map[string]any); return v }
func arr(m map[string]any, key string) []any          { v, _ := m[key].([]any); return v }
func str(m map[string]any, key string) string         { v, _ := m[key].(string); return v }
func boolean(m map[string]any, key string) bool       { v, _ := m[key].(bool); return v }
func keys[V any](m map[string]V) []string {
	result := make([]string, 0, len(m))
	for key := range m {
		result = append(result, key)
	}
	sort.Strings(result)
	return result
}

type gap struct{ category, reason string }

func (e *gap) Error() string                    { return e.reason }
func unsupported(category, reason string) error { return &gap{category, reason} }
func classify(err error) string {
	if g, ok := err.(*gap); ok {
		return g.category
	}
	return convert.Schema
}

func mergeReference(target, siblings map[string]any) map[string]any {
	result := map[string]any{}
	for key, value := range target {
		result[key] = value
	}
	for key, value := range siblings {
		if key == "$ref" {
			continue
		}
		result[key] = value
	}
	return result
}

func localReference(value any) bool {
	reference, ok := value.(string)
	return ok && strings.HasPrefix(reference, "#/")
}
