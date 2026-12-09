// oapigen completes goctl's Swagger contract, converts through kin-openapi,
// and emits the embedded OpenAPI document deterministically.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"

	"github.com/JimWen/secfabric/internal/app/restful/internal/types"
	"github.com/getkin/kin-openapi/openapi2"
	"github.com/getkin/kin-openapi/openapi2conv"
	"github.com/getkin/kin-openapi/openapi3"
)

type wire struct {
	path, method      string
	request, response any
}

var contracts = []wire{
	{"/dispatches", "post", types.OAPIDispatchRequest{}, types.DispatchResponse{}},
	{"/catalog", "get", types.CatalogFilter{}, types.CatalogResponse{}},
	{"/catalog/{id}", "get", types.CatalogIDRequest{}, types.CatalogEntry{}},
	{"/data/kinds", "get", nil, types.DataKindsResponse{}},
	{"/data/sources", "get", types.OAPIDataSourcesFilter{}, types.OAPIDataSourcesResponse{}},
	{"/data/search", "post", types.DataSearchRequest{}, types.DataSearchResponse{}},
	{"/capabilities", "get", types.OAPIListRequest{}, types.OAPICapabilitiesResponse{}},
	{"/devices", "get", types.OAPIDeviceFilter{}, types.OAPIDevicesResponse{}},
	{"/devices/{id}", "get", types.OAPIIDRequest{}, types.OAPIDeviceDetail{}},
	{"/devices/{id}/operations", "get", types.OAPIOperationsFilter{}, types.OAPIDeviceOperationsResponse{}},
	{"/query/capability", "post", types.OAPICapabilityQueryRequest{}, types.OAPICapabilityQueryResponse{}},
	{"/devices/{id}/operations/{op}/invoke", "post", types.OAPIInvokeRequest{}, types.OAPIOperationResult{}},
	{"/changes", "post", types.OAPIChangeRequest{}, types.OAPIChangeDetail{}},
	{"/changes", "get", types.OAPIChangeFilter{}, types.OAPIChangesResponse{}},
	{"/changes/{id}", "get", types.OAPIIDRequest{}, types.OAPIChangeDetail{}},
	{"/changes/{id}/approve", "post", types.OAPIDecisionRequest{}, types.OAPIChangeDetail{}},
	{"/changes/{id}/reject", "post", types.OAPIDecisionRequest{}, types.OAPIChangeDetail{}},
	{"/changes/{id}/rollback", "post", types.OAPIRollbackRequest{}, types.OAPIChangeDetail{}},
	{"/audit", "get", types.OAPIAuditRequest{}, types.OAPIAuditResponse{}},
	{"/openapi.json", "get", nil, types.OAPIDocument{}},
}

func main() {
	source := flag.String("swagger", ".cache/r6/oapi-swagger.json", "goctl Swagger input")
	output := flag.String("out", "internal/oapi", "output directory")
	flag.Parse()
	if err := generate(*source, *output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func generate(source, output string) error {
	raw, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	var swagger openapi2.T
	if err = json.Unmarshal(raw, &swagger); err != nil {
		return err
	}
	converted, err := openapi2conv.ToV3(&swagger)
	if err != nil {
		return err
	}

	encoded, err := json.Marshal(converted)
	if err != nil {
		return err
	}
	var doc map[string]any
	if err = json.Unmarshal(encoded, &doc); err != nil {
		return err
	}
	// goctl emits inline schemas and omits response-required and Go pointer
	// nullability. Complete these from the same DSL-generated Go types.
	enrich(doc)
	completed, _ := json.Marshal(doc)
	validated, e := openapi3.NewLoader().LoadFromData(completed)
	if e != nil {
		return e
	}
	if e = validated.Validate(context.Background()); e != nil {
		return e
	}
	if err = os.MkdirAll(output, 0755); err != nil {
		return err
	}
	if err = write(output+"/openapi30.json", doc); err != nil {
		return err
	}
	doc["openapi"] = "3.1.0"
	doc["jsonSchemaDialect"] = "https://json-schema.org/draft/2020-12/schema"
	normalize31(doc)
	return write(output+"/openapi.json", doc)
}
func write(path string, v any) error {
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		return e
	}
	return os.WriteFile(path, append(b, '\n'), 0644)
}
func object(v any) map[string]any { m, _ := v.(map[string]any); return m }
func enrich(doc map[string]any) {
	for key := range doc {
		if strings.HasPrefix(key, "x-") {
			delete(doc, key)
		}
	}
	doc["servers"] = []any{map[string]any{"url": "/", "description": "This SecFabric instance"}}
	doc["info"] = map[string]any{"title": "SecFabric OAPI", "version": "v1", "description": "Stable integration contract. API Tokens only; every write uses the same governance service as the console.", "license": map[string]any{"name": "Apache-2.0"}}
	doc["security"] = []any{map[string]any{"bearerAuth": []any{}}}
	schemas := map[string]any{"Error": wireSchema(reflect.TypeOf(types.OAPIErrorResponse{}), false)}
	doc["components"] = map[string]any{"securitySchemes": map[string]any{"bearerAuth": map[string]any{"type": "http", "scheme": "bearer", "bearerFormat": "sfp_ API Token"}}, "schemas": schemas}
	paths := object(doc["paths"])
	for _, c := range contracts {
		enrichOperation(object(object(paths["/oapi/v1"+c.path])[c.method]), c)
	}
}
func enrichOperation(op map[string]any, c wire) {
	summaries := map[string]string{
		"post /dispatches": "Dispatch an event through governed ticket rules",
		"get /catalog":     "Browse package catalog", "get /catalog/{id}": "Inspect a catalog package",
		"get /capabilities": "List available capabilities", "get /devices": "List authorized devices", "post /query/capability": "Query a capability",
		"post /devices/{id}/operations/{op}/invoke": "Invoke a read-only operation", "post /changes": "Create a governed change", "get /changes": "List changes",
		"get /changes/{id}": "Inspect a change", "post /changes/{id}/approve": "Approve a change", "post /changes/{id}/reject": "Reject a change",
		"post /changes/{id}/rollback": "Roll back a change", "get /audit": "Read audit events", "get /openapi.json": "Read the OpenAPI document",
	}
	op["summary"] = summaries[c.method+" "+c.path]
	if c.path == "/openapi.json" {
		op["security"] = []any{}
	}
	responses := object(op["responses"])
	success := object(responses["200"])
	success["description"] = "Successful response"
	success["content"] = map[string]any{"application/json": map[string]any{"schema": wireSchema(reflect.TypeOf(c.response), false)}}
	for _, status := range []string{"400", "401", "403", "404", "405", "409", "413", "415", "429", "500", "502", "503"} {
		response := map[string]any{"description": "See docs/api/error-codes.md; requestId correlates safe diagnostics.", "content": map[string]any{"application/json": map[string]any{"schema": map[string]any{"$ref": "#/components/schemas/Error"}}}}
		if status == "429" {
			response["headers"] = map[string]any{"Retry-After": map[string]any{"description": "Seconds until the next allowed request (rounded up).", "schema": map[string]any{"type": "integer", "minimum": 1}}}
		}
		responses[status] = response
	}
	for _, v := range list(op["parameters"]) {
		normalizeParameter(object(v))
	}
	if c.method == "post" {
		schema := wireSchema(reflect.TypeOf(c.request), true)
		if c.path == "/data/search" {
			props := object(schema["properties"])
			props["limit"] = map[string]any{"type": "integer", "minimum": 1, "maximum": 1000, "default": 1000}
		}
		op["requestBody"] = map[string]any{"required": true, "content": map[string]any{"application/json": map[string]any{"schema": schema, "example": example(c.path)}}}
	}
}
func normalizeParameter(p map[string]any) {
	delete(p, "allowEmptyValue")
	schema := object(p["schema"])
	switch p["name"] {
	case "page":
		schema["minimum"] = 1
		schema["default"] = 1
	case "pageSize":
		schema["minimum"] = 1
		schema["maximum"] = 200
		schema["default"] = 20
	case "id":
		if schema["type"] == "integer" {
			schema["minimum"] = 1
		}
	}
}
func list(v any) []any { a, _ := v.([]any); return a }
func wireSchema(t reflect.Type, request bool) map[string]any {
	if t.Kind() == reflect.Pointer {
		s := wireSchema(t.Elem(), request)
		s["nullable"] = true
		return s
	}
	switch t.Kind() {
	case reflect.Interface:
		return map[string]any{"nullable": true}
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int64:
		return map[string]any{"type": "integer", "format": "int64"}
	case reflect.Float64:
		return map[string]any{"type": "number", "format": "double"}
	case reflect.Map:
		return map[string]any{"type": "object", "additionalProperties": wireSchema(t.Elem(), request), "nullable": !request}
	case reflect.Slice:
		return map[string]any{"type": "array", "items": wireSchema(t.Elem(), request), "nullable": !request}
	case reflect.Struct:
		return structSchema(t, request)
	default:
		panic("unsupported DSL type: " + t.String())
	}
}
func structSchema(t reflect.Type, request bool) map[string]any {
	props := map[string]any{}
	required := []string{}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		if f.Anonymous && tag == "" {
			embedded := wireSchema(f.Type, request)
			for name, schema := range object(embedded["properties"]) {
				props[name] = schema
			}
			required = append(required, embedded["required"].([]string)...)
			continue
		}
		if tag == "" || tag == "-" {
			continue
		}
		name := strings.Split(tag, ",")[0]
		s := wireSchema(f.Type, request)
		if strings.HasSuffix(name, "At") || name == "ts" || name == "at" || name == "deviceRevision" {
			s["format"] = "date-time"
		}
		props[name] = s
		if !strings.Contains(tag, ",optional") && !strings.Contains(tag, ",omitempty") {
			required = append(required, name)
		}
	}
	sort.Strings(required)
	return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
}
func normalize31(v any) {
	switch x := v.(type) {
	case map[string]any:
		if nullable, ok := x["nullable"].(bool); ok {
			delete(x, "nullable")
			if nullable {
				if typ, ok := x["type"].(string); ok {
					x["type"] = []any{typ, "null"}
				}
			}
		}
		for _, child := range x {
			normalize31(child)
		}
	case []any:
		for _, child := range x {
			normalize31(child)
		}
	}
}
func example(path string) map[string]any {
	switch path {
	case "/dispatches":
		return map[string]any{"kind": "event", "event": map[string]any{"host_ip": "192.0.2.10", "pname": "example"}, "reason": "Investigate detected event"}
	case "/data/search":
		return map[string]any{"kind": "event", "dataTypes": []any{"process_start"}, "time": map[string]any{"earliest": "-1h", "latest": "now"}, "filter": map[string]any{"field": "pname", "op": "eq", "value": "nginx"}, "limit": 1000}
	case "/query/capability":
		return map[string]any{"capability": "blocklist.read", "selector": map[string]any{"labels": map[string]any{"zone": "boundary"}}, "input": map[string]any{}}
	case "/changes":
		return map[string]any{"capability": "network.block_ip", "selector": map[string]any{"deviceIds": []any{1}}, "input": map[string]any{"ip": "192.0.2.123"}, "reason": "Incident INC-123", "ttl": "1h"}
	case "/changes/{id}/approve", "/changes/{id}/reject":
		return map[string]any{"comment": "Reviewed incident INC-123"}
	case "/changes/{id}/rollback":
		return map[string]any{"reason": "Incident resolved"}
	default:
		return map[string]any{"input": map[string]any{}}
	}
}
