package openapi

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/JimWen/secfabric/internal/convert"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

var idSeparators = regexp.MustCompile(`[^a-z0-9_]+`)
var pathSlot = regexp.MustCompile(`\{([^{}]+)\}`)

func NormalizeID(value string) string {
	value = strings.Trim(idSeparators.ReplaceAllString(strings.ToLower(value), "."), ".")
	if value == "" {
		return "operation"
	}
	return value
}

func (d document) operation(path, method, id string, item, raw map[string]any) (pkgspec.Operation, error) {
	op := pkgspec.Operation{ID: id, Kind: "mutation", Risk: "L2", SourceRef: method + " " + path, Title: pkgspec.Localized{"en": id, "zh": id}, Input: pkgspec.Schema{"type": "object", "properties": map[string]any{}}, Request: pkgspec.Request{Method: method, Path: path, Query: map[string]any{}, Headers: map[string]any{}}, Response: pkgspec.Response{Success: "resp.status >= 200 && resp.status < 300"}}
	if method == http.MethodGet || method == http.MethodHead {
		op.Kind = "readonly"
		op.Risk = "L0"
		op.Idempotent = true
	}
	if title := str(raw, "summary"); title != "" {
		op.Title = pkgspec.Localized{"en": title, "zh": title}
	}
	if !strings.HasPrefix(path, "/") || strings.ContainsAny(path, "?#\\\r\n") || strings.Contains(path, "${") || strings.HasPrefix(path, "//") {
		return op, unsupported(convert.Path, "path cannot be represented safely")
	}
	if len(arr(raw, "servers")) > 0 || len(arr(item, "servers")) > 0 {
		return op, unsupported(convert.Path, "operation/path server overrides require manual routing")
	}
	if err := d.parameters(&op, item, raw); err != nil {
		return op, err
	}
	for _, index := range pathSlot.FindAllStringIndex(op.Request.Path, -1) {
		if index[0] == 0 || op.Request.Path[index[0]-1] != '$' {
			return op, unsupported(convert.Path, "path placeholder has no declared parameter")
		}
	}
	if err := d.body(&op, raw); err != nil {
		return op, err
	}
	output, err := d.output(raw)
	op.Output = output
	return op, err
}

func (d document) parameters(op *pkgspec.Operation, item, raw map[string]any) error {
	combined := map[string]map[string]any{}
	for _, entry := range append(append([]any{}, arr(item, "parameters")...), arr(raw, "parameters")...) {
		parameter, ok := entry.(map[string]any)
		if !ok {
			return unsupported(convert.Schema, "parameter must be an object")
		}
		resolved, err := d.resolve(parameter)
		if err != nil {
			return err
		}
		combined[str(resolved, "in")+":"+str(resolved, "name")] = resolved
	}
	for _, key := range keys(combined) {
		if err := d.parameter(op, combined[key]); err != nil {
			return err
		}
	}
	return nil
}

func (d document) parameter(op *pkgspec.Operation, p map[string]any) error {
	where, name := str(p, "in"), str(p, "name")
	if where != "path" && where != "query" && where != "header" {
		return unsupported(convert.Schema, "parameter location is unsupported")
	}
	if name == "" || strings.ContainsAny(name, "\r\n") || strings.Contains(name, "${") {
		return unsupported(convert.Schema, "invalid parameter name")
	}
	if len(obj(p, "content")) > 0 || boolean(p, "allowReserved") {
		return unsupported(convert.Schema, "parameter content or allowReserved requires manual serialization")
	}
	spec, err := d.schema(p["schema"])
	if err != nil {
		return err
	}
	if err = parameterEncoding(where, p, spec); err != nil {
		return err
	}
	if where == "header" && !boolean(p, "required") {
		return unsupported(convert.Schema, "optional header omission is not expressible in SFP v1")
	}
	group := where
	if where == "header" {
		group = "headers"
	}
	property := obj(op.Input, "properties")
	container := obj(property, group)
	if container == nil {
		container = map[string]any{"type": "object", "properties": map[string]any{}}
		property[group] = container
	}
	obj(container, "properties")[name] = spec
	if boolean(p, "required") || where == "path" {
		container["required"] = appendUnique(arr(container, "required"), name)
		op.Input["required"] = appendUnique(arr(op.Input, "required"), group)
	}
	accessor := "input." + group + "[" + quote(name) + "]"
	switch where {
	case "path":
		if !strings.Contains(op.Request.Path, "{"+name+"}") {
			return unsupported(convert.Path, "path parameter does not occur in path")
		}
		op.Request.Path = strings.ReplaceAll(op.Request.Path, "{"+name+"}", "${"+accessor+"}")
	case "query":
		if !boolean(p, "required") {
			accessor = "has(input.query) && " + quote(name) + " in input.query ? " + accessor + " : null"
		}
		op.Request.Query[name] = "${" + accessor + "}"
	case "header":
		if strings.EqualFold(name, "Authorization") {
			return unsupported(convert.Auth, "Authorization header parameter must be modeled by a security scheme")
		}
		op.Request.Headers[name] = "${" + accessor + "}"
	}
	return nil
}

func parameterEncoding(where string, p, spec map[string]any) error {
	typ := str(spec, "type")
	style := str(p, "style")
	expected := "simple"
	if where == "query" {
		expected = "form"
	}
	if style != "" && style != expected {
		return unsupported(convert.Schema, "parameter serialization style is unsupported")
	}
	if typ == "array" && where == "query" {
		if value, exists := p["explode"]; exists && value != true {
			return unsupported(convert.Schema, "non-exploded query arrays are unsupported")
		}
		item := obj(spec, "items")
		if str(item, "type") == "string" || str(item, "type") == "integer" || str(item, "type") == "number" || str(item, "type") == "boolean" {
			return nil
		}
	}
	if typ != "string" && typ != "integer" && typ != "number" && typ != "boolean" {
		return unsupported(convert.Schema, "complex or untyped parameter serialization is unsupported")
	}
	return nil
}

func (d document) body(op *pkgspec.Operation, raw map[string]any) error {
	if raw["requestBody"] == nil {
		return nil
	}
	body, err := d.resolve(obj(raw, "requestBody"))
	if err != nil {
		return err
	}
	content := obj(body, "content")
	if len(content) != 1 || content["application/json"] == nil {
		return unsupported(convert.Body, "only one application/json request body is supported")
	}
	media := obj(content, "application/json")
	if len(obj(media, "encoding")) > 0 {
		return unsupported(convert.Body, "request body encoding is unsupported")
	}
	spec, err := d.schema(media["schema"])
	if err != nil {
		return err
	}
	spec, err = requestSchema(spec)
	if err != nil {
		return err
	}
	if err = ensureJSONBodyRepresentable(spec); err != nil {
		return err
	}
	obj(op.Input, "properties")["body"] = spec
	if boolean(body, "required") {
		op.Input["required"] = appendUnique(arr(op.Input, "required"), "body")
		op.Request.Body = "${input.body}"
	} else {
		op.Request.Body = "${has(input.body) ? input.body : null}"
	}
	return nil
}

func (d document) output(raw map[string]any) (pkgspec.Schema, error) {
	outputs := []any{}
	for _, code := range keys(obj(raw, "responses")) {
		if !strings.HasPrefix(code, "2") {
			continue
		}
		response, err := d.resolve(obj(obj(raw, "responses"), code))
		if err != nil {
			return nil, err
		}
		content, err := d.responseSchemas(response)
		if err != nil {
			return nil, err
		}
		outputs = append(outputs, content...)

	}
	if len(outputs) == 0 {
		return nil, nil
	}
	if len(outputs) == 1 {
		return outputs[0].(map[string]any), nil
	}
	return pkgspec.Schema{"anyOf": outputs}, nil
}
func appendUnique(values []any, v string) []any {
	for _, value := range values {
		if value == v {
			return values
		}
	}
	return append(values, v)
}
func quote(s string) string { return fmt.Sprintf("%q", s) }

func (d document) responseSchemas(response map[string]any) ([]any, error) {
	outputs := []any{}
	for _, media := range keys(obj(response, "content")) {
		if media != "application/json" {
			return nil, unsupported(convert.Schema, "non-JSON success response requires manual output mapping")
		}
		spec, err := d.schema(obj(obj(response, "content"), media)["schema"])
		if err != nil {
			return nil, err
		}
		outputs = append(outputs, spec)
	}
	return outputs, nil
}
