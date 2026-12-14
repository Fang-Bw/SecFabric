package restful

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/capability"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/legacy"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/stretchr/testify/require"
)

func TestOAPIEveryEndpointMatchesGeneratedContract(t *testing.T) {
	f, _, deviceID := oapiFixture(t)
	issued, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"all-endpoint-contract","scopes":["dispatch:execute","data:search","device:read","package:read","query:execute","change:read","change:create","change:approve","change:rollback","audit:read"]}`, 200)
	token := issued["secret"].(string)
	document, _ := f.request("GET", "/oapi/v1/openapi.json", "", 200)
	raw, err := os.ReadFile("../../oapi/openapi30.json")
	require.NoError(t, err)
	static, err := openapi3.NewLoader().LoadFromData(raw)
	require.NoError(t, err)
	require.NoError(t, static.Validate(context.Background()))
	static.Servers = openapi3.Servers{&openapi3.Server{URL: f.server.URL}} // Resolve the document's relative server against its serving origin.
	router, err := legacy.NewRouter(static)
	require.NoError(t, err)
	covered := map[string]bool{}
	request := func(method, path, body string, status int) map[string]any {
		t.Helper()
		req, err := http.NewRequest(method, f.server.URL+path, strings.NewReader(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		route, params, err := router.FindRoute(req)
		require.NoError(t, err)
		input := &openapi3filter.RequestValidationInput{Request: req, PathParams: params, Route: route, Options: &openapi3filter.Options{AuthenticationFunc: openapi3filter.NoopAuthenticationFunc}}
		require.NoError(t, openapi3filter.ValidateRequest(context.Background(), input), method+" "+path)
		result, resp := f.request(method, path, body, status, "Authorization", "Bearer "+token)
		data, err := json.Marshal(result)
		require.NoError(t, err)
		validation := &openapi3filter.ResponseValidationInput{RequestValidationInput: input, Status: status, Header: resp.Header, Options: &openapi3filter.Options{IncludeResponseStatus: true}}
		validation.SetBodyBytes(data)
		require.NoError(t, openapi3filter.ValidateResponse(context.Background(), validation), method+" "+path)
		operation := document["paths"].(map[string]any)[route.Path].(map[string]any)[strings.ToLower(method)].(map[string]any)
		if method == "POST" {
			var value any
			require.NoError(t, json.Unmarshal([]byte(body), &value))
			validateOAPIValue(t, document, contractMedia(operation["requestBody"])["schema"], value)
			validateNormalizedCapabilityInput(t, document, operation, route.Path, value.(map[string]any), result)
		}
		response := operation["responses"].(map[string]any)[idPath(float64(status))]
		validateOAPIValue(t, document, contractMedia(response)["schema"], result)
		covered[method+" "+route.Path] = true
		return result
	}
	request("GET", "/oapi/v1/openapi.json", "", 200)
	request("GET", "/oapi/v1/data/kinds", "", 200)
	request("GET", "/oapi/v1/data/sources", "", 200)
	request("POST", "/oapi/v1/dispatches", `{"kind":"event","event":{"host_ip":"192.0.2.10"},"reason":"contract dispatch"}`, 200)
	search := request("POST", "/oapi/v1/data/search", `{"kind":"event","limit":1000}`, 200)
	request("GET", "/oapi/v1/data/searches/"+search["id"].(string)+"/events?page=1&pageSize=10", "", 200)
	for _, path := range []string{"capabilities", "devices", "changes", "audit", "catalog"} {
		request("GET", "/oapi/v1/"+path+"?page=1&pageSize=2", "", 200)
	}
	request("GET", "/oapi/v1/catalog/demo-firewall", "", 200)
	request("POST", "/oapi/v1/query/capability", `{"capability":"blocklist.read","selector":{"deviceIds":[`+deviceID+`]}}`, 200)
	nullInput, _ := f.request("POST", "/oapi/v1/query/capability", `{"capability":"blocklist.read","input":null}`, 400, "Authorization", "Bearer "+token)
	require.Equal(t, "SF_INVALID_ARGUMENT", nullInput["code"], "explicit null is rejected before capability normalization")
	request("GET", "/oapi/v1/devices/"+deviceID, "", 200)
	request("GET", "/oapi/v1/devices/"+deviceID+"/operations", "", 200)
	request("POST", "/oapi/v1/devices/"+deviceID+"/operations/blocklist.list/invoke", `{}`, 200)
	c := request("POST", "/oapi/v1/changes", `{"capability":"network.block_ip","selector":{"deviceIds":[`+deviceID+`]},"input":{"ip":"192.0.2.88"},"reason":"contract L1"}`, 200)
	broken := map[string]any{}
	encodedBroken, _ := json.Marshal(c)
	require.NoError(t, json.Unmarshal(encodedBroken, &broken))
	broken["targets"].([]any)[0].(map[string]any)["deviceId"] = "not-an-id"
	changeOperation := document["paths"].(map[string]any)["/oapi/v1/changes"].(map[string]any)["post"].(map[string]any)
	changeSchema := contractMedia(changeOperation["responses"].(map[string]any)["200"])["schema"]
	require.Error(t, compileOAPIValue(t, document, changeSchema).Validate(broken), "target identity is a stable typed contract")
	id := idPath(c["id"])
	request("GET", "/oapi/v1/changes/"+id, "", 200)
	request("POST", "/oapi/v1/changes/"+id+"/rollback", `{"reason":"contract restore"}`, 200)
	l2body := `{"capability":"network.block_ip","selector":{"deviceIds":[` + deviceID + `]},"input":{"ip":"203.0.112.0/20"},"reason":"contract L2","idempotencyKey":"contract-reject"}`
	c = request("POST", "/oapi/v1/changes", l2body, 200)
	require.Equal(t, "pending_approval", c["status"])
	self, _ := f.request("POST", "/oapi/v1/changes/"+idPath(c["id"])+"/approve", `{"comment":"self forbidden"}`, 403, "Authorization", "Bearer "+token)
	require.Equal(t, "SF_SELF_APPROVAL", self["code"])
	settings, _ := f.request("GET", "/api/v1/settings/guardrails", "", 200)
	settings["allowSelfApproval"] = true
	encoded, _ := json.Marshal(settings)
	f.request("PUT", "/api/v1/settings/guardrails", string(encoded), 200)
	request("POST", "/oapi/v1/changes/"+idPath(c["id"])+"/reject", `{"comment":"contract reject"}`, 200)
	c = request("POST", "/oapi/v1/changes", strings.ReplaceAll(l2body, "contract-reject", "contract-approve"), 200)
	request("POST", "/oapi/v1/changes/"+idPath(c["id"])+"/approve", `{"comment":"contract approve"}`, 200)
	for path, item := range static.Paths.Map() {
		for method := range item.Operations() {
			require.True(t, covered[method+" "+path], "missing real endpoint contract: %s %s", method, path)
		}
	}
}

// Keep raw HTTP validation above independent of normalization. This second
// check validates the explicitly declared capability contract after the same
// runtime transformation, using the returned domain value for governed changes.
func validateNormalizedCapabilityInput(t *testing.T, document, operation map[string]any, path string, request, response map[string]any) {
	t.Helper()
	if path != "/oapi/v1/query/capability" && path != "/oapi/v1/changes" {
		return
	}
	id := request["capability"].(string)
	var normalized any
	if path == "/oapi/v1/changes" {
		normalized = response["input"]
	} else {
		definition, found := capability.Lookup(id)
		require.True(t, found)
		input, _ := request["input"].(map[string]any)
		var err error
		normalized, err = runner.Input(definition, input)
		require.NoError(t, err)
	}
	branches := contractMedia(operation["requestBody"])["schema"].(map[string]any)["oneOf"].([]any)
	for _, item := range branches {
		branch := item.(map[string]any)
		if branch["title"] != id {
			continue
		}
		extension := branch["x-sf-input-normalization"].(map[string]any)
		require.EqualValues(t, 1, extension["version"])
		validateOAPIValue(t, document, extension["schema"], normalized)
		return
	}
	t.Fatalf("No normalization declaration for %s", id)
}
func contractMedia(value any) map[string]any {
	return value.(map[string]any)["content"].(map[string]any)["application/json"].(map[string]any)
}
func validateOAPIValue(t *testing.T, document map[string]any, schema, value any) {
	t.Helper()
	require.NoError(t, compileOAPIValue(t, document, schema).Validate(value))
}
func compileOAPIValue(t *testing.T, document map[string]any, schema any) *jsonschema.Schema {
	t.Helper()
	resource := map[string]any{"$schema": "https://json-schema.org/draft/2020-12/schema", "components": document["components"], "checked": schema}
	raw, err := json.Marshal(resource)
	require.NoError(t, err)
	decoded, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	require.NoError(t, err)
	compiler := jsonschema.NewCompiler()
	require.NoError(t, compiler.AddResource("urn:secfabric:oapi:contract", decoded))
	compiled, err := compiler.Compile("urn:secfabric:oapi:contract#/checked")
	require.NoError(t, err)
	return compiled
}
