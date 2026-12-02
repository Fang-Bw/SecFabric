package oapi

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/JimWen/secfabric/internal/capability"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/schema"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/stretchr/testify/require"
)

func compileRequest(t *testing.T, doc map[string]any, path string) *jsonschema.Schema {
	t.Helper()
	operation := obj(obj(obj(doc["paths"])[path])["post"])
	return compileSchema(t, doc, media(obj(operation["requestBody"]))["schema"])
}
func compileSchema(t *testing.T, doc map[string]any, checked any) *jsonschema.Schema {
	t.Helper()
	resource := map[string]any{"components": doc["components"], "checked": checked}
	raw, err := json.Marshal(resource)
	require.NoError(t, err)
	decoded, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	require.NoError(t, err)
	compiler := jsonschema.NewCompiler()
	require.NoError(t, compiler.AddResource("urn:sf:dynamic", decoded))
	schema, err := compiler.Compile("urn:sf:dynamic#/checked")
	require.NoError(t, err)
	return schema
}
func TestDynamicSchemaRequiresCapabilityInputAndPreservesLocalRefs(t *testing.T) {
	definitions := capability.List()
	definitions = append(definitions, capability.Definition{ID: "x-example.lookup", Kind: "readonly", Risk: "L0", Input: map[string]any{"type": "object", "required": []any{"target"}, "properties": map[string]any{"target": map[string]any{"$ref": "#/$defs/target"}}, "$defs": map[string]any{"target": map[string]any{"type": "string", "minLength": 3}}}, Output: map[string]any{"type": "object"}})
	doc, err := Document(definitions)
	require.NoError(t, err)
	mutation := compileRequest(t, doc, "/oapi/v1/changes")
	missing := map[string]any{"capability": "network.block_ip", "selector": map[string]any{}, "reason": "incident"}
	require.NoError(t, mutation.Validate(missing), "raw envelope leaves capability semantics to documented normalization")
	missing["input"] = map[string]any{"ip": "192.0.2.1"}
	require.NoError(t, mutation.Validate(missing), "top-level reason supplies capability reason")
	query := compileRequest(t, doc, "/oapi/v1/query/capability")
	require.NoError(t, query.Validate(map[string]any{"capability": "x-example.lookup", "input": map[string]any{"target": "host"}}))
	require.NoError(t, query.Validate(map[string]any{"capability": "x-example.lookup", "input": map[string]any{"target": "x"}}), "raw input object has no pretended post-normalization constraints")
	normalized := normalizationSchema(t, doc, "/oapi/v1/query/capability", "x-example.lookup")
	require.Error(t, normalized.Validate(map[string]any{"target": "x"}))
	require.NoError(t, query.Validate(map[string]any{"capability": "blocklist.read"}))
}

func TestDynamicRequestMatchesRunnerDefaultsAndCompositions(t *testing.T) {
	cases := []struct {
		name, schema string
		inputs       []map[string]any
	}{
		{"normalized-unique-items", `{"type":"object","properties":{"rows":{"type":"array","uniqueItems":true,"items":{"type":"object","properties":{"count":{"type":"integer","default":3}}}}}}`, []map[string]any{nil, {}, {"rows": []any{map[string]any{}, map[string]any{"count": float64(3)}}}, {"rows": []any{map[string]any{}, map[string]any{"count": float64(4)}}}}},
		{"minimum-default-properties", `{"type":"object","minProperties":1,"properties":{"count":{"type":"integer","default":3}}}`, []map[string]any{nil, {}, {"count": float64(4)}}},
		{"dependency-default-properties", `{"type":"object","properties":{"x":{"type":"string","default":"ok"}},"dependentRequired":{"x":["target"]}}`, []map[string]any{nil, {}, {"target": "host"}}},
		{"shared-branch-reference", `{"type":"object","properties":{"a":{"$ref":"#/$defs/row"},"b":{"anyOf":[{"$ref":"#/$defs/row"},{"type":"boolean"}]}},"$defs":{"row":{"type":"object","required":["count"],"properties":{"count":{"type":"integer","default":3}}}}}`, []map[string]any{nil, {}, {"a": map[string]any{}, "b": map[string]any{}}, {"a": map[string]any{}, "b": map[string]any{"count": float64(3)}}}},
		{"embedded-id", `{"$id":"https://schemas.example.invalid/root","type":"object","required":["target"],"properties":{"target":{"$ref":"child#target"}},"$defs":{"child":{"$id":"child","$anchor":"target","type":"string","minLength":3}}}`, []map[string]any{nil, {}, {"target": "host"}, {"target": "x"}}},
		{"escaped-pointer-default", `{"type":"object","required":["count"],"properties":{"count":{"$ref":"#/$defs/a~1b~0c"}},"$defs":{"a/b~c":{"type":"integer","default":3}}}`, []map[string]any{nil, {}, {"count": float64(4)}, {"count": "bad"}}},
		{"dynamic-anchor", `{"$dynamicAnchor":"node","type":"object","required":["target"],"properties":{"target":{"type":"string"},"child":{"$dynamicRef":"#node"}}}`, []map[string]any{nil, {}, {"target": "host"}, {"target": "host", "child": map[string]any{}}, {"target": "host", "child": map[string]any{"target": "ok"}}}},
		{"anchor", `{"type":"object","required":["target"],"properties":{"target":{"$ref":"#target"}},"$defs":{"target":{"$anchor":"target","type":"string","minLength":3}}}`, []map[string]any{nil, {}, {"target": "host"}, {"target": "x"}}},
		{"ref-default", `{"type":"object","required":["count"],"properties":{"count":{"$ref":"#/$defs/count"}},"$defs":{"count":{"type":"integer","default":3}}}`, []map[string]any{nil, {}, {"count": float64(4)}, {"count": "bad"}}},
		{"allof-required", `{"type":"object","allOf":[{"required":["target"],"properties":{"target":{"type":"string"}}}]}`, []map[string]any{nil, {}, {"target": "host"}}},
		{"allof-default", `{"type":"object","required":["count"],"allOf":[{"properties":{"count":{"$ref":"#/$defs/count"}}}],"$defs":{"count":{"type":"integer","default":3}}}`, []map[string]any{nil, {}, {"count": "bad"}}},
		{"ref-object-default", `{"type":"object","required":["options"],"properties":{"options":{"$ref":"#/$defs/options"}},"$defs":{"options":{"type":"object","default":{},"required":["count"],"properties":{"count":{"type":"integer","default":3}}}}}`, []map[string]any{nil, {}, {"options": map[string]any{}}, {"options": map[string]any{"count": "bad"}}}},
		{"anyof-not-guessed", `{"type":"object","anyOf":[{"required":["count"],"properties":{"count":{"type":"integer","default":3}}},{"required":["target"],"properties":{"target":{"type":"string"}}}]}`, []map[string]any{nil, {}, {"count": float64(3)}, {"target": "host"}}},
		{"array-ref-default", `{"type":"object","required":["rows"],"properties":{"rows":{"type":"array","items":{"$ref":"#/$defs/row"}}},"$defs":{"row":{"type":"object","required":["count"],"properties":{"count":{"type":"integer","default":3}}}}}`, []map[string]any{nil, {}, {"rows": []any{map[string]any{}}}, {"rows": []any{map[string]any{"count": "bad"}}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var input map[string]any
			require.NoError(t, json.Unmarshal([]byte(tc.schema), &input))
			definition := capability.Definition{ID: "x-example." + tc.name, Kind: "readonly", Risk: "L0", Input: input, Output: map[string]any{"type": "object"}}
			_, err := schema.Compile(input)
			require.NoError(t, err)
			doc, err := Document([]capability.Definition{definition})
			require.NoError(t, err)
			compiled := compileRequest(t, doc, "/oapi/v1/query/capability")
			normalizedSchema := normalizationSchema(t, doc, "/oapi/v1/query/capability", definition.ID)
			for index, value := range tc.inputs {
				_, runtimeErr := runner.Input(definition, value)
				request := map[string]any{"capability": definition.ID}
				if value != nil {
					request["input"] = value
				}
				rawErr := compiled.Validate(request)
				if value == nil {
					require.Equal(t, runtimeErr == nil, rawErr == nil, "omitted readonly input uses real empty-input acceptance")
				} else {
					require.NoError(t, rawErr, "raw object envelope is independently valid")
				}
				raw := value
				if raw == nil {
					raw = map[string]any{}
				}
				normalized, err := schema.Defaults(definition.Input, raw)
				require.NoError(t, err)
				publicErr := normalizedSchema.Validate(normalized)
				require.Equal(t, runtimeErr == nil, publicErr == nil, "case %d runtime=%v normalized schema=%v", index, runtimeErr, publicErr)
			}
		})
	}
}

func TestDynamicAnchorsIsolateCapabilitiesAndPreserveLiteralData(t *testing.T) {
	literal := map[string]any{"$ref": "#must-stay-data", "$id": "literal-id", "$anchor": "literal-anchor"}
	definitions := []capability.Definition{}
	for _, id := range []string{"x-example.first", "x-example.second"} {
		input := map[string]any{"type": "object", "properties": map[string]any{"target": map[string]any{"$ref": "#target"}, "literal": map[string]any{"const": literal, "default": literal, "enum": []any{literal}, "examples": []any{literal}}}, "$defs": map[string]any{"target": map[string]any{"$anchor": "target", "type": "string"}}}
		definitions = append(definitions, capability.Definition{ID: id, Kind: "readonly", Input: input, Output: input})
	}
	doc, err := Document(definitions)
	require.NoError(t, err)
	compiled := compileRequest(t, doc, "/oapi/v1/query/capability")
	for _, definition := range definitions {
		semantics := normalizationSchema(t, doc, "/oapi/v1/query/capability", definition.ID)
		require.NoError(t, semantics.Validate(map[string]any{"target": "ok", "literal": literal}))
		require.NoError(t, compiled.Validate(map[string]any{"capability": definition.ID, "input": map[string]any{"target": "ok", "literal": literal}}))
		component := obj(obj(obj(doc["components"])["schemas"])[definition.ID+".input"])
		property := obj(obj(component["properties"])["literal"])
		require.Equal(t, literal, property["const"])
		require.Equal(t, literal, property["default"])
		require.Equal(t, []any{literal}, property["enum"])
		require.Equal(t, []any{literal}, property["examples"])
	}
}

func normalizationSchema(t *testing.T, doc map[string]any, path, capability string) *jsonschema.Schema {
	t.Helper()
	operation := obj(obj(obj(doc["paths"])[path])["post"])
	branches := obj(media(obj(operation["requestBody"]))["schema"])["oneOf"].([]any)
	for _, branch := range branches {
		value := obj(branch)
		if obj(obj(value["properties"])["capability"])["const"] != capability {
			continue
		}
		normalization := obj(value["x-sf-input-normalization"])
		require.NotNil(t, normalization, "wire schema must expose its separate semantic validation stage")
		require.EqualValues(t, 1, normalization["version"])
		require.Equal(t, "after-normalization", normalization["schemaStage"])
		require.Equal(t, "empty-object", normalization["omittedInput"])
		require.Equal(t, false, normalization["branchDefaults"])
		return compileSchema(t, doc, normalization["schema"])
	}
	t.Fatalf("missing dynamic branch %s", capability)
	return nil
}

func TestDynamicRawEnvelopeAndMutationNormalizationDeclaration(t *testing.T) {
	doc, err := Document(capability.List())
	require.NoError(t, err)
	raw := compileRequest(t, doc, "/oapi/v1/changes")
	envelope := map[string]any{"capability": "network.block_ip", "reason": "incident", "selector": map[string]any{}, "input": map[string]any{"ip": "192.0.2.1"}}
	require.NoError(t, raw.Validate(envelope))
	for _, invalid := range []any{"text", []any{}, nil} {
		envelope["input"] = invalid
		require.Error(t, raw.Validate(envelope))
	}
	operation := obj(obj(obj(doc["paths"])["/oapi/v1/changes"])["post"])
	branches := obj(media(obj(operation["requestBody"]))["schema"])["oneOf"].([]any)
	for _, branch := range branches {
		declaration := obj(obj(branch)["x-sf-input-normalization"])
		require.Equal(t, "governed-change-input-v1", declaration["pipeline"])
		require.NotEmpty(t, obj(declaration["envelopeFields"])["reason"])
		require.NotEmpty(t, obj(declaration["envelopeFields"])["ttl"])
	}
	normalized := normalizationSchema(t, doc, "/oapi/v1/changes", "network.block_ip")
	require.Error(t, normalized.Validate(map[string]any{"ip": "192.0.2.1"}), "complete capability schema retains its reason requirement")
	definition, _ := capability.Lookup("network.block_ip")
	input, err := schema.Defaults(definition.Input, map[string]any{"ip": "192.0.2.1", "reason": "incident"})
	require.NoError(t, err)
	require.NoError(t, normalized.Validate(input))
}
