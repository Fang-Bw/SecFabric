package flocks

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	conv "github.com/JimWen/secfabric/internal/convert"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"sigs.k8s.io/yaml"
)

const Commit = "dde8faafd00fa7ea580701751c697b9094a4bcb8"

type Converter struct{}

func (Converter) Name() string { return "flocks" }

type provider struct {
	Name, Vendor, Version string
	Fields                []struct {
		Key, Label, Storage, InputType, Placeholder string
		Required                                    bool
		Default                                     any
	} `json:"-"`
	Credentials []credentialField `json:"credential_fields"`
}
type credentialField struct {
	Key, Label, Storage, Placeholder string
	InputType                        string `json:"input_type"`
	Required                         bool
	Default                          any
}
type catalog struct {
	BasePath string `json:"base_path"`
	Entries  []struct{ Method, Path, Kind, Description, Module, Function string }
}

func (Converter) Convert(ctx context.Context, src conv.Source, opt conv.Options) (*pkgspec.Package, *conv.Report, error) {
	b, err := os.ReadFile(filepath.Join(src.Path, "_provider.yaml"))
	if err != nil {
		return nil, nil, err
	}
	var info provider
	if err = yaml.UnmarshalStrict(b, &info); err != nil { // provider files contain intentionally unmodeled UI hints.
		if err = yaml.Unmarshal(b, &info); err != nil {
			return nil, nil, err
		}
	}
	if info.Vendor == "" || info.Version == "" {
		return nil, nil, fmt.Errorf("provider vendor and version are required")
	}
	name := strings.ToLower(strings.ReplaceAll(filepath.Base(filepath.Clean(src.Path)), "_", "-"))
	if opt.Name != "" {
		name = opt.Name
	}
	builtin := builtinPath(src.Path)
	plugin := strings.ToLower(strings.ReplaceAll(filepath.Base(filepath.Clean(src.Path)), "_", "-"))
	ref := "flocks@" + Commit + ":.flocks/flockshub/plugins/tools/device/" + filepath.Base(filepath.Clean(src.Path))
	if builtin {
		ref = "flocks@" + Commit + ":.flocks/plugins/tools/device/" + filepath.Base(filepath.Clean(src.Path))
	}
	p := conv.NewPackage(name, slug(info.Vendor, "-"), slug(plugin, "-"), "flocks", ref)
	p.Metadata.ProductVersions = info.Version
	p.Metadata.License = "Apache-2.0"
	p.Metadata.Source.UpstreamLicense = "Apache-2.0"
	p.Metadata.Redistributable = true
	p.Metadata.DeviceTypes = []string{deviceType(name)}
	p.Connector.Credentials = credentials(info)
	p.Connector.HTTP.TLSVerify = "${config.tls_verify}"
	p.Connector.HTTP.RateLimit = pkgspec.RateLimit{RPS: 5, Burst: 10}
	r := &conv.Report{Converter: "flocks", Source: ref, PathSource: "static", Warnings: []string{conv.GeneratedNotice, "Interfaces are inferred from the pinned handler and tool YAML; 需真机验证. All generated inputs and responses are synthetic request-shape fixtures."}}
	if !builtin || !builtinAuth(p, r, plugin) {
		auth(p, r, plugin)
	}
	defer r.Recount()
	handlers, err := filepath.Glob(filepath.Join(src.Path, "*.py"))
	if err != nil {
		return nil, r, err
	}
	if len(handlers) == 0 {
		return nil, r, fmt.Errorf("no static handler files")
	}
	sources := map[string]string{}
	for _, file := range handlers {
		raw, readErr := os.ReadFile(file)
		if readErr != nil {
			return nil, r, readErr
		}
		sources[filepath.Base(file)] = string(raw)
	}
	var entries []endpoint
	var aliases map[string]string
	if builtin {
		entries, aliases, err = builtinEntries(src.Path, sources, r)
	} else {
		entries, aliases, err = sourceEntries(src.Path, sources[filepath.Base(handlers[0])], r)
	}
	if err != nil {
		return nil, r, err
	}
	seen := map[string]int{}
	operations := map[string]string{}
	for _, e := range entries {
		appendOperation(p, r, e, plugin, seen, operations)
	}
	if len(p.Operations) == 0 {
		return nil, r, fmt.Errorf("no representable HTTP operation in source; see conversion gaps")
	}
	for alias, key := range aliases {
		if id := operations[key]; id != "" {
			operations[alias] = id
		}
	}
	if err := selectProbe(src.Path, p, operations); err != nil {
		return nil, r, err
	}
	for i := range r.Entries {
		entry := &r.Entries[i]
		if (entry.Status == conv.NeedsManual || entry.Status == conv.Unsupported) && entry.GapType == "" {
			entry.GapType = conv.ConverterGap
		}
	}
	p.Files["NOTICE"] = []byte("secfabric device package. Authored and maintained by secfabric contributors.\n")
	p.Files["LICENSE"] = []byte("SPDX-License-Identifier: Apache-2.0\nLicensed under the Apache License, Version 2.0.\nhttps://www.apache.org/licenses/LICENSE-2.0\n")
	p.Files["README.md"] = []byte("# " + name + "\n\n" + conv.TargetNotice + "\n\n" + conv.GeneratedNotice + "\n\nReview authentication, input mappings and response semantics before device use. TLS verification defaults to true. Offline cases use synthetic data.\n\n" + strings.Join(r.Warnings, "\n\n") + "\n")
	loaded, err := conv.Finalize(ctx, p, r)
	return loaded, r, err
}
func deviceType(name string) string {
	if strings.Contains(name, "waf") {
		return "waf"
	}
	if strings.Contains(name, "edr") || strings.Contains(name, "muyun") {
		return "edr"
	}
	return "firewall"
}
func slug(s, separator string) string {
	s = regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(strings.ToLower(s), separator)
	s = strings.Trim(s, separator)
	if s == "" {
		s = "operation"
	}
	if s[0] >= '0' && s[0] <= '9' {
		s = "device" + separator + s
	}
	return s
}
func credentials(info provider) pkgspec.Schema {
	properties := map[string]any{"base_url": pkgspec.Schema{"type": "string", "format": "uri", "title": "Device URL", "x-sf-input": "url"}, "tls_verify": pkgspec.Schema{"type": "boolean", "default": true, "title": "Verify TLS certificate"}}
	required := []string{"base_url"}
	for _, f := range info.Credentials {
		field := pkgspec.Schema{"type": "string", "title": "Credential: " + f.Key, "x-sf-input": f.InputType}
		if f.Storage == "secret" {
			field["x-sf-secret"] = true
		}
		if f.Default != nil && f.Key != "base_url" {
			field["default"] = fmt.Sprint(f.Default)
		}
		if !f.Required && f.Default == nil && f.Key != "base_url" {
			field["default"] = ""
		}
		properties[f.Key] = field
		if f.Required && f.Key != "base_url" {
			required = append(required, f.Key)
		}
	}
	return pkgspec.Schema{"type": "object", "properties": properties, "required": required}
}
func sourceEntries(dir, source string, r *conv.Report) ([]endpoint, map[string]string, error) {
	source = pythonText(source, false)
	catalogs, err := filepath.Glob(filepath.Join(dir, "*_api_catalog.json"))
	if err != nil {
		return nil, nil, err
	}
	if len(catalogs) > 0 {
		return catalogEntries(catalogs[0], source, r)
	}
	actions, err := readActions(dir)
	if err != nil {
		return nil, nil, err
	}
	found := extract(source)
	readStringDictionary(source, found)
	if strings.Contains(filepath.Base(dir), "360_") {
		readDocumentedMethods(source, found)
	}
	var entries []endpoint
	keys := make([]string, 0, len(actions))
	for key := range actions {
		keys = append(keys, key)
	}
	// Documented raw methods are separate inventory entries, not silently discarded.
	for key := range found {
		if strings.HasPrefix(key, "documented:") {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	for _, key := range keys {
		e, ok := found[key]
		if !ok {
			e = endpoint{Action: key, Problem: "action contains unsupported control flow or no statically known HTTP request"}
		}
		if info, exists := actions[key]; exists {
			e.Origin = strings.TrimSuffix(info.File, ".yaml") + "." + key
			if info.Kind != "" {
				e.Kind = info.Kind
			}
		} else {
			handlers, err := filepath.Glob(filepath.Join(dir, "*.py"))
			if err != nil {
				return nil, nil, err
			}
			if len(handlers) > 0 {
				e.Origin = strings.TrimSuffix(filepath.Base(handlers[0]), ".py") + "." + key
			}
		}
		entries = append(entries, e)
	}
	return entries, map[string]string{}, nil
}
func catalogEntries(file, source string, r *conv.Report) ([]endpoint, map[string]string, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, nil, err
	}
	var c catalog
	if err = json.Unmarshal(b, &c); err != nil {
		return nil, nil, err
	}
	r.PathSource = "catalog"
	entries := make([]endpoint, 0, len(c.Entries))
	aliases := map[string]string{}
	for _, row := range c.Entries {
		e := endpoint{Method: row.Method, Path: c.BasePath + row.Path, Kind: row.Kind, Description: row.Description, BodyMode: "raw", Query: true}
		if row.Module != "" {
			e.Method = "POST"
			e.Path = "/v1.0/rest/"
			e.Action = row.Module + "." + row.Function
			e.BodyMode = "secgate"
			e.Description = e.Action
		}
		if strings.Contains(row.Method, ".") {
			e.Method = "POST"
			e.Path = "/rpc"
			e.Action = row.Method
			e.BodyMode = "muyun"
		}
		if e.Action == "" {
			e.Action = row.Method + " " + e.Path
		}
		e.Origin = strings.TrimSuffix(filepath.Base(file), ".json") + "." + e.Action
		entries = append(entries, e)
	}
	for alias, e := range extract(source) {
		aliases[alias] = e.Method + " " + c.BasePath + e.Path
	}
	// Group tool descriptions map aliases onto existing entries; no duplicate operation.
	files, _ := filepath.Glob(filepath.Join(filepath.Dir(file), "*.yaml"))
	re := regexp.MustCompile(`- ([a-zA-Z0-9_]+): (GET|POST|PUT|PATCH|DELETE|HEAD) ([/a-zA-Z0-9_{}.-]+)`)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, nil, err
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			aliases[m[1]] = m[2] + " " + c.BasePath + m[3]
		}
	}
	readRPCAliases(source, aliases)
	attachAliases(entries, aliases)
	return entries, aliases, nil
}
func readStringDictionary(source string, result map[string]endpoint) {
	for key, value := range stringDictionaryEntries(source) {
		if !strings.HasPrefix(value, "/") {
			continue
		}
		if _, ok := result[key]; !ok {
			result[key] = endpoint{Action: key, Method: "GET", Path: value, BodyMode: "none", Query: true}
		}
	}
}
func readDocumentedMethods(source string, result map[string]endpoint) {
	source = pythonText(source, false)
	start := strings.Index(source, "DOCUMENTED_API_METHODS:")
	if start < 0 {
		return
	}
	body := source[start:]
	end := strings.Index(body, "\n}")
	if end < 0 {
		return
	}
	body = body[:end]
	re := regexp.MustCompile(`(?m)^\s*["'](/[^"']+)["']:\s*(?:_methods\()?([\["'A-Z, ]+)`)
	methods := regexp.MustCompile(`["'](GET|POST|PUT|PATCH|DELETE|HEAD)["']`)
	for _, m := range re.FindAllStringSubmatch(body, -1) {
		for _, method := range methods.FindAllStringSubmatch(m[2], -1) {
			key := "documented:" + method[1] + " " + m[1]
			result[key] = endpoint{Action: key, Method: method[1], Path: m[1], BodyMode: "raw", Query: true}
		}
	}
}
func readRPCAliases(source string, aliases map[string]string) {
	source = pythonText(source, false)
	method := regexp.MustCompile(`^[A-Za-z0-9_]+\.[A-Za-z0-9_]+$`)
	for key, value := range stringDictionaryEntries(source) {
		if method.MatchString(value) {
			aliases[key] = value
		}
	}
	re := regexp.MustCompile(`(?s)"([a-z0-9_]+)":\s*\{\s*"module":\s*"([^"]+)",\s*"function":\s*"([^"]+)"`)
	for _, m := range re.FindAllStringSubmatch(source, -1) {
		aliases[m[1]] = m[2] + "." + m[3]
	}
}

func attachAliases(entries []endpoint, aliases map[string]string) {
	byAction := map[string]int{}
	for i, entry := range entries {
		byAction[entry.Action] = i
	}
	for alias, action := range aliases {
		if i, found := byAction[action]; found {
			entries[i].Aliases = append(entries[i].Aliases, alias)
		}
	}
	for i := range entries {
		sort.Strings(entries[i].Aliases)
	}
}
