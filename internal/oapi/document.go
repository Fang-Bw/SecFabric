// Package oapi serves the generated contract plus current capability schemas.
package oapi

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"

	"github.com/JimWen/secfabric/internal/capability"
	schemautil "github.com/JimWen/secfabric/internal/schema"
)

//go:embed openapi.json
var base []byte

const docCacheLimit = 64

var docCache = struct {
	sync.RWMutex
	encoded map[[32]byte][]byte
}{encoded: map[[32]byte][]byte{}}

// Document returns an independent copy; capability schemas are public package
// contracts, never device configuration, credentials or authorization grants.
func Document(definitions []capability.Definition) (map[string]any, error) {
	var key [32]byte
	cacheable := false
	if raw, err := json.Marshal(definitions); err == nil {
		key = sha256.Sum256(raw)
		cacheable = true
		docCache.RLock()
		cached := docCache.encoded[key]
		docCache.RUnlock()
		if cached != nil {
			var out map[string]any
			if err := json.Unmarshal(cached, &out); err == nil {
				return out, nil
			}
		}
	}
	var doc map[string]any
	if err := json.Unmarshal(base, &doc); err != nil {
		return nil, err
	}
	schemas := obj(obj(doc["components"])["schemas"])
	for _, definition := range definitions {
		if err := registerSchemas(schemas, definition); err != nil {
			return nil, err
		}
	}
	for _, route := range []struct{ path, kind string }{{"/oapi/v1/query/capability", "readonly"}, {"/oapi/v1/changes", "mutation"}} {
		if err := inject(obj(obj(obj(doc["paths"])[route.path])["post"]), route.kind, definitions); err != nil {
			return nil, err
		}
	}
	if cacheable {
		if encoded, err := json.Marshal(doc); err == nil {
			docCache.Lock()
			if len(docCache.encoded) >= docCacheLimit {
				clear(docCache.encoded)
			}
			docCache.encoded[key] = encoded
			docCache.Unlock()
		}
	}
	return doc, nil
}
func registerSchemas(schemas map[string]any, definition capability.Definition) error {
	for _, entry := range []struct {
		name   string
		schema map[string]any
	}{{"input", definition.Input}, {"output", definition.Output}} {
		if _, err := schemautil.Compile(entry.schema); err != nil {
			return err
		}
		key := definition.ID + "." + entry.name
		relocated, err := relocate(copyObject(entry.schema), key)
		if err != nil {
			return err
		}
		schemas[key] = relocated
	}
	return nil
}

func obj(v any) map[string]any { m, _ := v.(map[string]any); return m }
func copyObject(m map[string]any) map[string]any {
	b, _ := json.Marshal(m)
	var out map[string]any
	_ = json.Unmarshal(b, &out)
	return out
}
func media(m map[string]any) map[string]any { return obj(obj(m["content"])["application/json"]) }
func inject(op map[string]any, kind string, definitions []capability.Definition) error {
	request := media(obj(op["requestBody"]))
	response := media(obj(obj(op["responses"])["200"]))
	requests, responses := []any{}, []any{}
	for _, d := range definitions {
		if d.Kind != kind {
			continue
		}
		input := copyObject(obj(request["schema"]))
		props := obj(input["properties"])
		props["capability"] = map[string]any{"type": "string", "const": d.ID}
		// JSON Schema validates the actual wire envelope. Capability constraints
		// apply after domain normalization and are described explicitly below;
		// defaults are annotations, not a standard JSON Schema input transform.
		props["input"] = map[string]any{"type": "object"}
		if kind == "readonly" && !acceptsEmpty(d.Input) {
			input["required"] = append(input["required"].([]any), "input")
		}
		input["x-sf-input-normalization"] = normalizationDeclaration(d)
		input["title"] = d.ID
		requests = append(requests, input)
		output := copyObject(obj(response["schema"]))
		outputProps := obj(output["properties"])
		outputProps["capability"] = map[string]any{"type": "string", "const": d.ID}
		ref := map[string]any{"$ref": "#/components/schemas/" + d.ID + ".output"}
		if kind == "readonly" {
			row := obj(obj(outputProps["results"])["items"])
			obj(row["properties"])["data"] = ref
		} else {
			row := obj(obj(outputProps["targets"])["items"])
			obj(row["properties"])["output"] = map[string]any{"anyOf": []any{ref, map[string]any{"type": "null"}}}
		}
		responses = append(responses, output)
	}
	if len(requests) > 0 {
		request["schema"] = map[string]any{"oneOf": requests}
		response["schema"] = map[string]any{"oneOf": responses}
	}
	return nil
}

// The extension points at the complete, unweakened capability schema. Consumers
// can validate the wire envelope independently, then validate normalized input
// against this schema. Mutation normalization belongs to the governed domain.
func normalizationDeclaration(definition capability.Definition) map[string]any {
	declaration := map[string]any{
		"version":        1,
		"schema":         map[string]any{"$ref": "#/components/schemas/" + definition.ID + ".input"},
		"schemaStage":    "after-normalization",
		"pipeline":       "capability-input-v1",
		"omittedInput":   "empty-object",
		"defaults":       []any{"properties", "items", "prefixItems", "$ref", "allOf"},
		"branchDefaults": false,
	}
	if definition.Kind == "mutation" {
		declaration["pipeline"] = "governed-change-input-v1"
		declaration["envelopeFields"] = map[string]any{
			"reason": "Envelope reason overrides input.reason when declared, before defaults.",
			"ttl":    "Envelope ttl takes precedence over defaulted input.ttl; network.block_* and host.isolate fall back to 24h. A canonical positive duration is injected when declared.",
		}
		declaration["governance"] = "The change domain also normalizes targets, consumes allowInternal, and applies authorization and guardrails before capability validation. The returned change.input is the normalized value."
		if capability.IsCollaboration(definition.ID) {
			declaration["envelopeFields"].(map[string]any)["ttl"] = "Collaboration capabilities reject explicit TTL with SF_GUARD_TTL; no TTL is injected or scheduled."
			declaration["governance"] = "Built-in collaboration mutations require reason, authorization, rate and batch-size checks, idempotency, audit and notifications. Device-target, protection-list and network-width guards do not apply. Irreversible collaboration can remain L1. The returned change.input is the normalized value."
		}
	}
	return declaration
}

func acceptsEmpty(input map[string]any) bool {
	normalized, err := schemautil.Defaults(input, map[string]any{})
	if err != nil {
		return false
	}
	compiled, err := schemautil.Compile(input)
	return err == nil && compiled.Validate(normalized) == nil
}

// Give every embedded schema its own resource identity. Local pointers, anchors
// and dynamic references then retain their original JSON Schema resource scope;
// two capabilities may safely use the same anchor name. Resource URIs identify
// embedded schemas only and never trigger a network fetch.
func relocate(schema map[string]any, key string) (map[string]any, error) {
	digest := sha256.Sum256([]byte(key))
	identity := "urn:secfabric:oapi:" + hex.EncodeToString(digest[:])
	base, _ := url.Parse("https://secfabric.invalid/schema")
	resources := map[string]string{base.String(): identity}
	nodes := []schemaResource{}
	collectResources(schema, "", base, identity, resources, &nodes)
	for _, node := range nodes {
		if err := relocateNode(node, resources); err != nil {
			return nil, err
		}
	}
	return schema, nil
}

type schemaResource struct {
	schema   map[string]any
	base     *url.URL
	identity string
}

func collectResources(node map[string]any, path string, base *url.URL, identity string, resources map[string]string, nodes *[]schemaResource) {
	local := ""
	if id, ok := node["$id"].(string); ok {
		reference, err := url.Parse(id)
		if err == nil {
			base = base.ResolveReference(reference)
		}
		digest := sha256.Sum256([]byte(path))
		local = identity + ":" + hex.EncodeToString(digest[:])
	}
	if path == "" {
		local = identity
	}
	if local != "" {
		resources[resourceURL(base)] = local
	}
	*nodes = append(*nodes, schemaResource{node, base, local})
	schemaChildren(node, func(child map[string]any, part string) {
		collectResources(child, path+part, base, identity, resources, nodes)
	})
}

func resourceURL(value *url.URL) string {
	copy := *value
	copy.Fragment, copy.RawFragment = "", ""
	return copy.String()
}

func relocateNode(node schemaResource, resources map[string]string) error {
	if node.identity != "" {
		node.schema["$id"] = node.identity
	}
	for _, keyword := range []string{"$ref", "$dynamicRef", "$recursiveRef"} {
		ref, ok := node.schema[keyword].(string)
		if !ok {
			continue
		}
		reference, err := url.Parse(ref)
		if err != nil {
			return fmt.Errorf("invalid embedded schema reference")
		}
		resolved := node.base.ResolveReference(reference)
		identity, ok := resources[resourceURL(resolved)]
		if !ok {
			return fmt.Errorf("external schema references are forbidden")
		}
		node.schema[keyword] = identity + "#" + resolved.EscapedFragment()
	}
	return nil
}

// Only schema-valued keywords are traversed. Annotation and instance data such
// as const/default/enum/examples may contain arbitrary "$ref" or "$id" keys.
func schemaChildren(node map[string]any, visit func(map[string]any, string)) {
	for _, keyword := range []string{"properties", "patternProperties", "$defs", "definitions", "dependentSchemas", "dependencies"} {
		for name, child := range obj(node[keyword]) {
			visitSchema(child, "/"+keyword+"/"+pointerEscape(name), visit)
		}
	}
	for _, keyword := range []string{"items", "contains", "additionalProperties", "unevaluatedProperties", "unevaluatedItems", "additionalItems", "not", "if", "then", "else", "propertyNames", "contentSchema"} {
		if child := obj(node[keyword]); child != nil {
			visit(child, "/"+keyword)
		}
	}
	for _, keyword := range []string{"oneOf", "anyOf", "allOf", "prefixItems", "items"} {
		children, _ := node[keyword].([]any)
		for index, child := range children {
			visitSchema(child, "/"+keyword+"/"+strconv.Itoa(index), visit)
		}
	}
}
func visitSchema(child any, path string, visit func(map[string]any, string)) {
	if value := obj(child); value != nil {
		visit(value, path)
	}
}
func pointerEscape(name string) string {
	return strings.ReplaceAll(strings.ReplaceAll(name, "~", "~0"), "/", "~1")
}
