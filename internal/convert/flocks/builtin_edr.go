package flocks

import (
	"net/url"
	"regexp"
	"sort"
	"strings"
)

// Collection sections are finite HTTP request shapes, not an implementation of
// the upstream collection loop, retry, pagination or readable-data projections.
func builtinEDREndpoint(sources map[string]string, item builtinAction) endpoint {
	if item.tool.Name == "sangfor_edr_auth" {
		return endpoint{Problem: "interactive browser login/captcha and persisted browser session lifecycle require protocol support"}
	}
	source := pythonText(sources[item.tool.Name+"_api.py"], false)
	if source == "" {
		return endpoint{Problem: "multi-file delegate has no static API definitions"}
	}
	if item.tool.Name == "sangfor_edr_advanced_threat" {
		return builtinEDRAdvanced(source, item.action)
	}
	action := item.action
	if item.tool.Name == "sangfor_edr_asset_inventory" {
		action = "inventory"
	}
	re := regexp.MustCompile(`(?m)^\s*["']` + regexp.QuoteMeta(action) + `["']:\s*(launch\(|\()`)
	m := re.FindStringSubmatchIndex(source)
	if len(m) == 0 {
		return endpoint{Problem: "section has no static request definition"}
	}
	args, _, ok := arguments(source, m[1]-1)
	if !ok || len(args) < 2 {
		return endpoint{Problem: "section request definition is incomplete"}
	}
	e := endpoint{Method: "POST", BodyMode: "object", Kind: "readonly"}
	if source[m[2]:m[3]] == "launch(" {
		opr, ok := stringLiteral(args[0])
		app, appOK := stringLiteral(args[1])
		if !ok || !appOK {
			return endpoint{Problem: "dynamic launch arguments require manual conversion"}
		}
		// Resolve the helper's format from source; do not invent a route for a section.
		helper := regexp.MustCompile(`return (f["'][^\n]+["']), payload`).FindStringSubmatch(source)
		if len(helper) == 0 {
			return endpoint{Problem: "launch helper is not a static format"}
		}
		e = builtinEDRPath(e, helper[1], map[string]string{"token": "{token}", "opr": opr})
		e.BodyDefaults = map[string]any{"auto": 1, "opr": opr, "app_args": map[string]any{"name": app, "options": map[string]any{}}}
		return e
	}
	pathArg := args[0]
	if method, ok := stringLiteral(pathArg); ok && isMethod(method) {
		e.Method = method
		pathArg = args[1]
	}
	return builtinEDRPath(e, pathArg, map[string]string{"token": "{token}"})
}
func builtinEDRPath(e endpoint, format string, aliases map[string]string) endpoint {
	raw, ok := stringLiteral(format)
	if !ok {
		e.Problem = "dynamic EDR request path"
		return e
	}
	path, problem := resolveFString(raw, "", aliases)
	if problem != "" {
		e.Problem = problem
		return e
	}
	parsed, err := url.Parse(path)
	if err != nil {
		e.Problem = "invalid EDR request path"
		return e
	}
	e.Path = parsed.Path
	e.FixedQuery = map[string]any{}
	for k, values := range parsed.Query() {
		if k != "s" {
			e.FixedQuery[k] = values[0]
		}
	}
	return e
}
func builtinEDRAdvanced(source, section string) endpoint {
	selection := regexp.MustCompile(`operation = ["']([a-zA-Z_]+)["'] if section == ["']([a-z_]+)["'] else ["']([a-zA-Z_]+)["']`).FindStringSubmatch(source)
	format := regexp.MustCompile(`(?m)^\s*(f["']/[^\n]+["']),\s*$`).FindStringSubmatch(source)
	if len(selection) == 0 || len(format) == 0 {
		return endpoint{Problem: "dynamic advanced-threat route"}
	}
	operation := selection[3]
	if section == selection[2] {
		operation = selection[1]
	}
	return builtinEDRPath(endpoint{Method: "POST", BodyMode: "object", Kind: "readonly"}, format[1], map[string]string{"token": "{token}", "operation": operation})
}

func builtinQueryExpression(values map[string]any) string {
	parts := []string{}
	for key, value := range values {
		text := value.(string)
		if strings.HasPrefix(text, "${") {
			text = strings.TrimSuffix(strings.TrimPrefix(text, "${"), "}")
		} else {
			text = "'" + strings.ReplaceAll(text, "'", `\'`) + "'"
		}
		parts = append(parts, "'"+key+"':"+text)
	}
	sort.Strings(parts)
	return "{" + strings.Join(parts, ",") + "}"
}
