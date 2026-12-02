package flocks

import (
	"regexp"
	"strings"
)

var builtinTableRE = regexp.MustCompile(`(?m)^([A-Z_][A-Z_0-9]*)(?:[^=\n]*)=\s*\{`)
var builtinFunctionRE = regexp.MustCompile(`(?m)^(?:async )?def ([a-zA-Z_][a-zA-Z0-9_]*)\(`)
var builtinRowRE = regexp.MustCompile(`(?m)^\s*["']([a-zA-Z0-9_]+)["']\s*:\s*((?:QueryActionSpec|PlatformActionSpec|ActionSpec)?\()`)
var builtinCallRE = regexp.MustCompile(`\b(_run_request|_json_request|_request_json|_request_bytes|_run_json_tool|_fetch_data|_request_signed_json|_download_request|_upload_file)\(`)

func builtinFunction(source, name string) string {
	source = pythonText(source, false)
	matches := builtinFunctionRE.FindAllStringSubmatchIndex(source, -1)
	for i, m := range matches {
		if source[m[2]:m[3]] != name {
			continue
		}
		end := len(source)
		if i+1 < len(matches) {
			end = matches[i+1][0]
		}
		return source[m[0]:end]
	}
	return ""
}
func builtinTables(source string) map[string]map[string]endpoint {
	source = pythonText(source, false)
	result := map[string]map[string]endpoint{}
	for _, m := range builtinTableRE.FindAllStringSubmatchIndex(source, -1) {
		_, end, ok := arguments(source, m[1]-1)
		if !ok {
			continue
		}
		result[source[m[2]:m[3]]] = builtinRows(source[m[1]:end-1], source)
	}
	return result
}
func builtinRows(rows, source string) map[string]endpoint {
	result := map[string]endpoint{}
	for _, m := range builtinRowRE.FindAllStringSubmatchIndex(rows, -1) {
		args, _, ok := arguments(rows, m[1]-1)
		if !ok || len(args) < 2 {
			continue
		}
		action := rows[m[2]:m[3]]
		e := endpoint{Action: action, BodyMode: "none"}
		first, firstOK := stringLiteral(args[0])
		switch {
		case strings.Contains(rows[m[4]:m[5]], "QueryActionSpec"):
			e.Method, e.Path, e.Query = "GET", first, true
		case firstOK && isMethod(first):
			e.Method = first
			e.Path, e.Problem = builtinStaticPath(args[1], source)
			e.Query = first == "GET" || strings.Contains(strings.Join(args, ","), "query_")
			if first != "GET" && first != "HEAD" {
				e.BodyMode = "raw"
			}
		case firstOK && strings.HasPrefix(first, "/"):
			// TDP JsonActionMap: the dispatcher always calls _post_json.
			if !strings.Contains(source, "async def _run_action_json_tool(") {
				continue
			}
			e.Method, e.Path, e.BodyMode = "POST", first, "raw"
		default:
			continue
		}
		all := strings.Join(args, ",")
		if strings.Contains(all, "binary=True") {
			e.Problem = "binary response requires local file artifact output"
		}
		if strings.Contains(all, "text/event-stream") {
			e.Problem = "SSE response stream is not representable by a bounded JSON response"
		}
		if strings.Contains(all, "skip_apikey=True") {
			e.NoAuth = true
		}
		result[action] = e
	}
	return result
}
func builtinStaticPath(value, prefix string) (string, string) {
	constants := map[string]string{}
	for _, m := range constantRE.FindAllStringSubmatch(prefix, -1) {
		delete(constants, m[1])
		if m[2] != "=" {
			continue
		}
		if s, ok := stringLiteral(m[3]); ok {
			constants[m[1]] = s
		}
	}
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "lambda p: ")
	if s, ok := constants[value]; ok {
		return s, ""
	}
	s, ok := stringLiteral(value)
	if !ok {
		return "", "dynamic path expression requires manual conversion"
	}
	if strings.HasPrefix(value, "f") {
		aliases := map[string]string{}
		parameter := regexp.MustCompile(`^(?:p\[['"]([a-zA-Z0-9_]+)['"]\]|_quote_param\(p,\s*['"]([a-zA-Z0-9_]+)['"]\))$`)
		for _, m := range bracesRE.FindAllStringSubmatch(s, -1) {
			if match := parameter.FindStringSubmatch(m[1]); len(match) > 0 {
				aliases[m[1]] = "{" + match[1] + match[2] + "}"
			}
		}
		if len(aliases) > 0 {
			return resolveFString(s, "", aliases)
		}
		return resolveFString(s, prefix, constants)
	}
	// Catalog placeholders include hyphenated REST names (NGSOC).
	return s, ""
}
func builtinEndpoint(plugin, source string, sources map[string]string, item builtinAction) endpoint {
	return builtinEndpointCached(plugin, source, sources, item, nil)
}

func builtinEndpointCached(plugin, source string, sources map[string]string, item builtinAction, cache map[string]map[string]map[string]endpoint) endpoint {
	source = pythonText(source, false)
	fn := builtinFunction(source, item.tool.Handler.Function)
	if plugin == "qingteng_v3_4_1_66" {
		source, fn = builtinDelegate(source, fn, sources)
	}
	if plugin == "tdp_v3_3_10" && strings.Contains(fn, "_get_binary(") {
		return endpoint{Problem: "binary response projection requires base64 metadata conversion"}
	}
	tables, cached := cache[source]
	if !cached {
		tables = builtinTables(source)
		if cache != nil {
			cache[source] = tables
		}
	}
	// Resolve an action only in tables used by this entry point, falling back
	// to globally unique table keys for the simple unified dispatchers.
	candidates := []endpoint{}
	for name, rows := range tables {
		if e, ok := rows[item.action]; ok && strings.Contains(fn, name) {
			candidates = append(candidates, e)
		}
	}
	if len(candidates) == 0 {
		group := regexp.MustCompile(`_dispatch_group\(ctx,\s*["']([a-z_]+)["']`).FindStringSubmatch(fn)
		selected := ""
		if len(group) > 0 {
			mapping := regexp.MustCompile(`["']` + regexp.QuoteMeta(group[1]) + `["']:\s*([A-Z_]+),`).FindStringSubmatch(source)
			if len(mapping) > 0 {
				selected = mapping[1]
			}
		}
		for name, rows := range tables {
			if selected != "" && name != selected {
				continue
			}
			if e, ok := rows[item.action]; ok {
				candidates = append(candidates, e)
			}
		}
	}
	if len(candidates) == 1 {
		return builtinAdjust(plugin, candidates[0], source, item)
	}
	if len(candidates) > 1 {
		return endpoint{Problem: "ambiguous action across dispatch tables requires scoped resolution"}
	}
	if e, ok := builtinFunctionEndpoint(plugin, fn, source, item); ok {
		return builtinAdjust(plugin, e, source, item)
	}
	if plugin == "sangfor_sip_v92" {
		// _ACTION_MAP names dedicated handlers, whose _fetch_data call has a literal endpoint.
		re := regexp.MustCompile(`["']` + regexp.QuoteMeta(item.action) + `["']:\s*(handle_[a-z_]+),`)
		if m := re.FindStringSubmatch(source); len(m) > 0 {
			item.tool.Input.Properties = nil
			if e, ok := builtinFunctionEndpoint(plugin, builtinFunction(source, m[1]), source, item); ok {
				return e
			}
		}
	}
	if plugin == "sangfor_edr_webcli" {
		return builtinEDREndpoint(sources, item)
	}
	found := extract(source)
	readStringDictionary(source, found)
	if e, ok := found[item.action]; ok {
		return builtinAdjust(plugin, e, source, item)
	}
	return endpoint{Problem: "tool entry point has dynamic routing, multiple requests or no statically known HTTP request"}
}
func builtinFunctionEndpoint(plugin, fn, source string, item builtinAction) (endpoint, bool) {
	var found []endpoint
	for _, loc := range builtinCallRE.FindAllStringSubmatchIndex(pythonText(fn, true), -1) {
		args, _, ok := arguments(fn, loc[1]-1)
		if !ok {
			continue
		}
		helper := fn[loc[2]:loc[3]]
		action := precedingAction(fn[:loc[0]])
		if len(item.tool.Input.Properties["action"].Enum) > 0 && action != item.action {
			continue
		}
		e := endpoint{BodyMode: "none"}
		offset := 0
		switch helper {
		case "_download_request":
			return endpoint{Problem: "binary response requires local file artifact output"}, true
		case "_upload_file":
			return endpoint{Problem: "multipart request body requires local file input"}, true
		case "_json_request":
			offset = 1
		case "_request_json", "_request_bytes":
			if plugin != "skyeye_v4_0_14_0_SP2" {
				continue
			}
			if len(args) < 1 {
				continue
			}
			e.Method = "GET"
			e.Query = true
			path, ok := stringLiteral(args[0])
			if !ok {
				continue
			}
			e.Path = "/skyeye/v1/" + path
			if helper == "_request_bytes" {
				e.Problem = "binary response projection requires base64 metadata conversion"
			}
		case "_run_json_tool":
			if len(args) < 3 {
				continue
			}
			e.Method = "POST"
			e.BodyMode = "raw"
			e.Path, e.Problem = builtinStaticPath(args[1], fn[:loc[0]])
		case "_fetch_data":
			if plugin != "sangfor_sip_v92" || len(args) < 3 {
				continue
			}
			path, ok := stringLiteral(args[2])
			if !ok {
				continue
			}
			e.Method, e.Path, e.Query = "GET", "/sangforinter/v1/data/"+path, true
		}
		if e.Method == "" {
			if len(args) < offset+2 {
				continue
			}
			e.Method, _ = stringLiteral(args[offset])
			if !isMethod(e.Method) {
				continue
			}
			e.Path, e.Problem = builtinStaticPath(args[offset+1], source[:strings.Index(source, fn)]+fn[:loc[0]])
			inferArguments(&e, args)
			e.NoAuth = strings.Contains(strings.Join(args, ","), "auth_required=False")
			if strings.Contains(strings.Join(args, ","), "data=") || (helper == "_json_request" && len(args) > 4) {
				e.BodyMode = "raw"
			}
			if helper == "_json_request" && len(args) > 3 {
				e.Query = true
			}
			for _, arg := range args {
				if strings.TrimSpace(arg) == "data={}" {
					e.BodyMode, e.StaticBody = "object", map[string]any{}
				}
			}
		}
		found = append(found, e)
	}
	if len(found) == 1 {
		return found[0], true
	}
	if len(found) > 1 {
		return endpoint{Problem: "multiple requests or conditional request shapes require manual conversion"}, true
	}
	return endpoint{}, false
}
func builtinAdjust(plugin string, e endpoint, source string, item builtinAction) endpoint {
	if plugin == "ngsoc_v4_15_1" {
		e.Path = "/api/v1" + e.Path
	}
	if plugin == "tdp_v3_3_10" {
		e.Query = false
		// All SYSTEM_STATUS_ENDPOINTS are sent by _post_json, not GET.
		if strings.Contains(e.Path, "-status") {
			e.Method, e.BodyMode, e.Kind = "POST", "object", "readonly"
		}
	}
	if plugin == "onesig_v2_5_3" {
		e.Query = false
	}
	return e
}

func builtinDelegate(source, fn string, sources map[string]string) (string, string) {
	file := regexp.MustCompile(`Path\(__file__\)\.with_name\(["']([a-zA-Z0-9_.]+)["']\)`).FindStringSubmatch(source)
	call := regexp.MustCompile(`return await core\.([a-zA-Z_]+)\(`).FindStringSubmatch(fn)
	if len(file) == 0 || len(call) == 0 {
		return source, fn
	}
	core, ok := sources[file[1]]
	if !ok {
		return source, fn
	}
	core = pythonText(core, false)
	return core, builtinFunction(core, call[1])
}
