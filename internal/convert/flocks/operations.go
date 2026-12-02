package flocks

import (
	"fmt"
	"net/url"
	"strings"

	conv "github.com/JimWen/secfabric/internal/convert"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

func appendOperation(p *pkgspec.Package, r *conv.Report, e endpoint, name string, seen map[string]int, operations map[string]string) {
	if e.Problem != "" || e.Path == "" || !isMethod(e.Method) {
		category, gap, reason := endpointGap(e, name)
		r.Entries = append(r.Entries, conv.Entry{Source: e.Action, Status: conv.Unsupported, Category: category, GapType: gap, Reason: reason})
		return
	}
	id := slug(e.Action, ".")
	if strings.HasPrefix(id, "documented.") {
		id = strings.TrimPrefix(id, "documented.")
	}
	seen[id]++
	if seen[id] > 1 {
		id = fmt.Sprintf("%s.%d", id, seen[id])
	}
	kind := e.Kind
	if kind == "" {
		kind = "mutation"
		if e.Method == "GET" || e.Method == "HEAD" || strings.HasPrefix(e.Action, "get_") {
			kind = "readonly"
		}
	}
	risk := "L2"
	if kind == "readonly" {
		risk = "L0"
	}
	title := e.Method + " " + e.Path
	origin := e.Origin
	if origin == "" {
		origin = e.Action
	}
	o := pkgspec.Operation{ID: id, Title: pkgspec.Localized{"zh": "请求 " + title, "en": title}, Kind: kind, Risk: risk, Idempotent: kind == "readonly", SourceRef: p.Metadata.Source.Ref + "#" + origin, Input: inputSchema(e), Request: pkgspec.Request{Method: e.Method, Path: e.Path}, Response: response(name)}
	for _, alias := range e.Aliases {
		o.Tags = append(o.Tags, "source-action:"+alias)
	}
	if e.Query {
		o.Request.Query = map[string]any{"$expr": "input.query"}
	}
	if e.FixedQuery != nil {
		o.Request.Query = e.FixedQuery
	}
	if strings.Contains(e.Path, "?") {
		u, err := url.Parse(e.Path)
		if err == nil {
			o.Request.Path = u.Path
			o.Request.Query = map[string]any{}
			for k, v := range u.Query() {
				o.Request.Query[k] = v[0]
			}
		}
	}
	if strings.HasPrefix(name, "onesig") && !isBuiltinPackage(p) && e.FixedQuery == nil && !strings.Contains(e.Path, "?") {
		o.Input["properties"].(map[string]any)["query"].(pkgspec.Schema)["properties"] = map[string]any{"lang": pkgspec.Schema{"default": "zh"}}
	}
	if strings.HasPrefix(name, "360-waf") && e.Query {
		o.Request.Query = map[string]any{"query": "${jsonCompact(input.query)}"}
	}
	o.Request.Path = bracesRE.ReplaceAllString(o.Request.Path, "${input.$1}")
	body(o.Input, &o.Request, e)
	if isBuiltinPackage(p) {
		builtinOperation(p, &o, e, name)
	}
	if e.BodyMode == "secgate" {
		o.Response = pkgspec.Response{}
	}
	status, category, reason := conv.Converted, "", ""
	if p.Connector.Auth.Type == "none" {
		status = conv.NeedsManual
		category = conv.Auth
		reason = "HTTP transport extracted; authentication incomplete; not a usable authenticated conversion"
		o.Tags = append(o.Tags, "needs-manual")
	}
	p.Operations = append(p.Operations, o)
	r.SourceRefs = append(r.SourceRefs, o.SourceRef)
	operations[e.Action] = id
	r.Entries = append(r.Entries, conv.Entry{Source: e.Action, Operation: id, Status: status, Category: category, Reason: reason})
	c := generatedCase(p, o, e, name)
	if isBuiltinPackage(p) {
		c = builtinCase(p, o, e, name, c)
	}
	p.Cases = append(p.Cases, c)
	r.Entries = append(r.Entries, conv.Entry{Source: e.Action, Operation: id, Status: conv.GeneratedCase, Reason: conv.GeneratedNotice})
}
func inputSchema(e endpoint) pkgspec.Schema {
	props := map[string]any{"query": pkgspec.Schema{"type": "object", "default": map[string]any{}}, "body": pkgspec.Schema{}}
	if e.BodyMode == "obj" || e.BodyMode == "object" || e.BodyMode == "secgate" || e.BodyMode == "muyun" {
		props["body"] = pkgspec.Schema{"type": "object", "default": map[string]any{}}
	}
	if e.BodyMode == "items" {
		props["body"] = pkgspec.Schema{"type": "array", "default": []any{}}
	}
	required := []string{}
	for _, m := range bracesRE.FindAllStringSubmatch(e.Path, -1) {
		props[m[1]] = pkgspec.Schema{"type": "string"}
		required = append(required, m[1])
	}
	return pkgspec.Schema{"type": "object", "properties": props, "required": required}
}
func body(input pkgspec.Schema, request *pkgspec.Request, e endpoint) {
	switch e.BodyMode {
	case "raw", "items":
		request.Body = "${has(input.body) ? input.body : null}"
	case "object":
		request.Body = "${input.body}"
	case "obj":
		request.Body = map[string]any{"obj": "${input.body}"}
	case "muyun":
		request.Body = map[string]any{"jsonrpc": "2.0", "id": "${uuid()}", "method": e.Action, "params": "${input.body}"}
	case "secgate":
		parts := strings.SplitN(e.Action, ".", 2)
		request.Method = ""
		request.Path = ""
		request.Query = nil
		request.Template = "rest_envelope"
		request.Params = map[string]any{"module": parts[0], "function": parts[1]}
		props := input["properties"].(map[string]any)
		props["page"] = pkgspec.Schema{"type": "integer", "default": 1}
		props["page_size"] = pkgspec.Schema{"type": "integer", "default": 20}
	}
}
func response(name string) pkgspec.Response {
	switch {
	case strings.HasPrefix(name, "chaitin-muyun"):
		return pkgspec.Response{Success: httpSuccess + " && (!has(resp.body.error) || resp.body.error == null)", Data: "has(resp.body.result) ? resp.body.result : resp.body", Error: map[string]string{"code": "has(resp.body.error.code) ? string(resp.body.error.code) : 'RPC_ERROR'", "message": "has(resp.body.error.message) ? string(resp.body.error.message) : 'JSON-RPC request failed'"}}
	case strings.HasPrefix(name, "sangfor-af"):
		return pkgspec.Response{Success: httpSuccess + " && (!has(resp.body.code) || resp.body.code == 0)", Data: "has(resp.body.data) ? resp.body.data : resp.body", Error: map[string]string{"code": "has(resp.body.code) ? string(resp.body.code) : 'HTTP_ERROR'", "message": "has(resp.body.message) ? string(resp.body.message) : 'AF request failed'"}}
	case strings.HasPrefix(name, "sangfor-atrust"):
		return pkgspec.Response{Success: httpSuccess + " && (!has(resp.body.code) || resp.body.code == null || resp.body.code in [0,'0','OK'])", Data: "resp.body"}
	case strings.HasPrefix(name, "chaitin-"):
		return pkgspec.Response{Success: httpSuccess + " && (!has(resp.body.err) || resp.body.err == null || resp.body.err == '')", Data: "resp.body"}
	default:
		return pkgspec.Response{Success: httpSuccess, Data: "resp.body"}
	}
}

func endpointGap(e endpoint, name string) (category, attribution, reason string) {
	category, attribution, reason = conv.Path, conv.ConverterGap, e.Problem
	if strings.Contains(e.Problem, "binary response projection") {
		return conv.Response, conv.ConverterGap, e.Problem
	}
	if strings.Contains(e.Problem, "interactive browser") {
		return conv.Auth, conv.ProtocolGap, e.Problem
	}
	if strings.Contains(e.Problem, "SSE response") {
		return conv.Response, conv.ProtocolGap, e.Problem
	}
	if strings.Contains(e.Problem, "multipart") || (strings.HasPrefix(name, "360-waf") && e.Action == "waf_file_upload") {
		return conv.Body, conv.ProtocolGap, "Multipart request body/local file input is not representable by the JSON-only request encoder"
	}
	if strings.Contains(e.Problem, "binary response") || (strings.HasPrefix(name, "360-waf") && e.Action == "waf_download_file") {
		return conv.Response, conv.ProtocolGap, "Source contract saves a local file and returns its path; bounded HTTP response bytes are supported, but artifact delivery is not"
	}
	if strings.Contains(e.Problem, "body") {
		category = conv.Body
	}
	return
}
