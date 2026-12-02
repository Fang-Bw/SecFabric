// Package octobus adapts the publicly documented OpenAPI/Connect network
// interface. It contains no OctoBus source or generated protocol code.
package octobus

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/JimWen/secfabric/internal/convert"
	"github.com/JimWen/secfabric/internal/convert/openapi"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"sigs.k8s.io/yaml"
)

const LocalOnly = "仅限本地使用，不得随 secfabric 分发。 Local use only; do not distribute with secfabric."

type Converter struct{}

func (Converter) Name() string { return "octobus" }
func (converter Converter) Convert(ctx context.Context, src convert.Source, opt convert.Options) (*pkgspec.Package, *convert.Report, error) {
	results, err := converter.ConvertAll(ctx, src, opt)
	if err != nil {
		return nil, nil, err
	}
	if len(results) != 1 {
		return nil, nil, fmt.Errorf("multiple OctoBus services found; select --service or use service-directory output")
	}
	return results[0].Package, results[0].Report, nil
}

func (Converter) ConvertAll(ctx context.Context, src convert.Source, opt convert.Options) ([]convert.Result, error) {
	if opt.Capset == "" {
		return nil, fmt.Errorf("OctoBus capset is required")
	}
	fetch := src
	if len(src.Data) == 0 && src.Path == "" {
		endpoint, err := openAPIEndpoint(src.URL, opt.Capset)
		if err != nil {
			return nil, err
		}
		fetch.URL = endpoint
	}
	data, err := convert.ReadSource(ctx, fetch)
	if err != nil {
		return nil, err
	}
	raw, err := yaml.YAMLToJSONStrict(data)
	if err != nil {
		return nil, fmt.Errorf("invalid OctoBus OpenAPI document")
	}
	var doc map[string]any
	if err = json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	groups, err := groupServices(doc)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(groups))
	for name := range groups {
		if opt.Service == "" || opt.Service == name {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	if len(names) == 0 {
		return nil, fmt.Errorf("requested OctoBus service was not found")
	}
	results := make([]convert.Result, 0, len(names))
	for _, service := range names {
		result, err := convertService(ctx, src, opt, doc, service, groups[service])
		if err != nil {
			return nil, fmt.Errorf("service %s: %w", service, err)
		}
		results = append(results, result)
	}
	return results, nil
}

func openAPIEndpoint(endpoint, capset string) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", fmt.Errorf("OctoBus URL must be an HTTP(S) base URL without credentials, query or fragment")
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/capsets/" + capset + "/openapi.json"
	u.RawPath = strings.TrimRight(u.EscapedPath(), "/")
	if strings.ContainsAny(capset, "/\\?#") {
		return "", fmt.Errorf("capset must be one path segment")
	}
	return u.String(), nil
}

type endpoint struct {
	path  string
	parts []string
	item  map[string]any
}

func groupServices(doc map[string]any) (map[string][]endpoint, error) {
	paths, ok := doc["paths"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("OctoBus OpenAPI paths are required")
	}
	groups := map[string][]endpoint{}
	for path, raw := range paths {
		parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
		item, ok := raw.(map[string]any)
		if !ok || len(parts) != 6 || parts[0] != "capsets" || parts[2] != "connect" || parts[4] == "" || parts[5] == "" {
			return nil, fmt.Errorf("undocumented OctoBus path shape; manual conversion required")
		}
		groups[parts[4]] = append(groups[parts[4]], endpoint{path, parts, item})
	}
	return groups, nil
}

func convertService(ctx context.Context, src convert.Source, opt convert.Options, doc map[string]any, service string, endpoints []endpoint) (convert.Result, error) {
	selected := map[string]any{}
	for key, value := range doc {
		selected[key] = value
	}
	paths, instance, sources, err := servicePaths(endpoints, service)
	if err != nil {
		return convert.Result{}, err
	}

	selected["paths"] = paths
	configureSecurity(selected, src.Token != "")
	name := opt.Name
	if name == "" {
		name = servicePackageName(service)
	}
	options := opt
	options.Name = name
	if options.Vendor == "" {
		options.Vendor = "octobus"
	}
	if options.Product == "" {
		options.Product = service
	}
	bytes, err := json.Marshal(selected)
	if err != nil {
		return convert.Result{}, err
	}
	converter := openapi.Converter{KindForOperation: methodKind}
	p, report, err := converter.Convert(ctx, convert.Source{Data: bytes}, options)
	if err != nil {
		return convert.Result{}, err
	}
	p.Metadata.Source = pkgspec.Source{Kind: "converted", From: "octobus", Ref: convert.SourceRef(src) + "#" + service, UpstreamLicense: "GPL-3.0"}
	p.Metadata.License = "GPL-3.0"
	p.Metadata.Redistributable = false
	credentials := p.Connector.Credentials["properties"].(map[string]any)
	credentials["capset"] = map[string]any{"type": "string", "default": opt.Capset}
	credentials["octobus_instance"] = map[string]any{"type": "string", "default": instance}
	required := []any{"base_url", "capset", "octobus_instance"}
	if src.Token != "" {
		required = append(required, "token")
	}
	p.Connector.Credentials["required"] = required
	for i := range p.Operations {
		p.Operations[i].SourceRef = restoreSource(p.Operations[i].SourceRef, sources)
	}
	for i := range report.Entries {
		report.Entries[i].Source = restoreSource(report.Entries[i].Source, sources)
	}
	if err = adaptOperations(p); err != nil {
		return convert.Result{}, err
	}
	report.Converter = "octobus"
	report.Source = convert.SourceRef(src) + "#" + service
	report.Warnings = []string{convert.GeneratedNotice, LocalOnly, "RPC kind is inferred from documented method prefixes; review mutation/L2 classifications."}
	p.Files["README.md"] = []byte("# " + name + "\n\n" + LocalOnly + "\n\n" + convert.GeneratedNotice + "\n\nSource: public OpenAPI network interface only. Configure base_url, capset and octobus_instance per device.\n")
	p.Files["LICENSE"] = []byte("Upstream license metadata: GPL-3.0.\n" + LocalOnly + "\nNo OctoBus implementation source is included.\n")
	p.Files["NOTICE"] = []byte("Converted by secfabric from the documented OpenAPI/Connect network interface; no OctoBus source copied.\n" + LocalOnly + "\n")
	p, err = convert.Finalize(ctx, p, report)
	return convert.Result{Package: p, Report: report}, err
}

func withoutRoutingParameters(entry endpoint) (map[string]any, error) {
	raw, err := json.Marshal(entry.item)
	if err != nil {
		return nil, err
	}
	var item map[string]any
	if err = json.Unmarshal(raw, &item); err != nil {
		return nil, err
	}
	names := map[string]bool{}
	for _, index := range []int{1, 3} {
		part := entry.parts[index]
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			names[strings.TrimSuffix(strings.TrimPrefix(part, "{"), "}")] = true
		}
	}
	removeParameters(item, names)
	for _, value := range item {
		if op, ok := value.(map[string]any); ok {
			removeParameters(op, names)
			delete(op, "security")
		}
	}
	return item, nil
}
func removeParameters(item map[string]any, names map[string]bool) {
	list, _ := item["parameters"].([]any)
	out := []any{}
	for _, value := range list {
		parameter, _ := value.(map[string]any)
		name, _ := parameter["name"].(string)
		if parameter["in"] != "path" || !names[name] {
			out = append(out, value)
		}
	}
	if len(out) > 0 {
		item["parameters"] = out
	} else {
		delete(item, "parameters")
	}
}
func configureSecurity(doc map[string]any, bearer bool) {
	doc["security"] = []any{}
	if !bearer {
		return
	}
	components, _ := doc["components"].(map[string]any)
	copy := map[string]any{}
	for key, value := range components {
		copy[key] = value
	}
	copy["securitySchemes"] = map[string]any{"secfabricBearer": map[string]any{"type": "http", "scheme": "bearer"}}
	doc["components"] = copy
	doc["security"] = []any{map[string]any{"secfabricBearer": []any{}}}
}
func methodKind(_, path string) string {
	method := path[strings.LastIndex(path, "/")+1:]
	for _, prefix := range []string{"Get", "List", "Query", "Search", "Describe", "Count", "Check", "Fetch", "Lookup", "Stat"} {
		if strings.HasPrefix(method, prefix) {
			return "readonly"
		}
	}
	return "mutation"
}
func adaptOperations(p *pkgspec.Package) error {
	for i := range p.Operations {
		op := &p.Operations[i]
		parts := strings.Split(strings.TrimPrefix(op.Request.Path, "/"), "/")
		op.Request.Path = "/capsets/${config.capset}/connect/${config.octobus_instance}/" + parts[4] + "/" + parts[5]
		op.Response.Error = map[string]string{"code": "has(resp.body.code) ? string(resp.body.code) : ''", "message": "has(resp.body.message) ? string(resp.body.message) : ''"}
	}
	for i := range p.Cases {
		op, _ := p.Operation(p.Cases[i].Operation)
		c, err := convert.NewGeneratedCase(p, op, p.Cases[i].Input, p.Cases[i].Mock[0].Respond)
		if err != nil {
			return err
		}
		p.Cases[i] = c
	}
	return nil
}

func servicePaths(endpoints []endpoint, service string) (map[string]any, string, map[string]string, error) {
	paths := map[string]any{}
	sources := map[string]string{}
	instance := "default"
	sort.Slice(endpoints, func(i, j int) bool { return endpoints[i].path < endpoints[j].path })
	for _, entry := range endpoints {
		path := "/capsets/demo/connect/example/" + service + "/" + entry.parts[5]
		if paths[path] != nil {
			return nil, "", nil, fmt.Errorf("duplicate service method across instance routes requires manual selection")
		}
		item, err := withoutRoutingParameters(entry)
		if err != nil {
			return nil, "", nil, err
		}
		paths[path] = item
		sources[path] = entry.path
		if !strings.HasPrefix(entry.parts[3], "{") {
			instance = entry.parts[3]
		}
	}
	return paths, instance, sources, nil
}
func servicePackageName(service string) string {
	parts := strings.FieldsFunc(strings.ToLower(service), func(char rune) bool { return !((char >= 'a' && char <= 'z') || (char >= '0' && char <= '9')) })
	return "octobus-" + strings.Join(parts, "-")
}
func restoreSource(source string, sources map[string]string) string {
	method, path, ok := strings.Cut(source, " ")
	if original, exists := sources[path]; ok && exists {
		return method + " " + original
	}
	return source
}
