// Package flocks converts pinned, declarative catalog entries and a deliberately
// bounded subset of Python syntax. It never imports or executes upstream code.
package flocks

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sigs.k8s.io/yaml"
	"strings"
)

type endpoint struct {
	Action, Origin, Method, Path, Kind, Description, BodyMode, Problem string
	Query                                                              bool
	FixedQuery                                                         map[string]any
	Aliases                                                            []string
	NoAuth                                                             bool
	StaticBody                                                         any
	BodyDefaults                                                       map[string]any
}

var constantRE = regexp.MustCompile(`(?m)^([A-Z][A-Z_0-9]*)[ \t]*([+*/%&|^-]?=)[ \t]*([^\n]+)`)
var callRE = regexp.MustCompile(`\b(_call|_request|_post)\(`)
var branchRE = regexp.MustCompile(`if action == ["']([^"']+)["']`)
var dictRE = regexp.MustCompile(`(?m)^\s*["']([a-zA-Z0-9_]+)["']\s*:\s*(?:ActionSpec)?\(`)
var paramsRE = regexp.MustCompile(`^params\.get\(['"]([a-zA-Z0-9_]+)['"],\s*['"]['"]\)$`)
var bracesRE = regexp.MustCompile(`\{([^{}]+)\}`)

func extract(source string) map[string]endpoint {
	source = pythonText(source, false)
	constants := map[string]string{}
	for _, m := range constantRE.FindAllStringSubmatch(source, -1) {
		delete(constants, m[1])
		if m[2] != "=" {
			continue
		}
		value, ok := stringLiteral(m[3])
		if !ok {
			continue
		}
		resolved, err := resolvePath(value, constants)
		if err == nil {
			constants[m[1]] = resolved
		}
	}
	result := map[string]endpoint{}
	for _, loc := range callRE.FindAllStringSubmatchIndex(pythonText(source, true), -1) {
		call := source[loc[2]:loc[3]]
		args, _, ok := arguments(source, loc[1]-1)
		if !ok {
			continue
		}
		action := callAction(args)
		if action == "" && call != "_call" {
			action = precedingAction(source[:loc[0]])
		}
		if action == "" {
			continue
		}
		offset := 0
		if call == "_request" {
			offset = 1
		}
		method, path := "POST", ""
		if call == "_post" && len(args) > 1 {
			path, _ = stringLiteral(args[1])
		} else if len(args) > offset+1 {
			method, _ = stringLiteral(args[offset])
			path, _ = stringLiteral(args[offset+1])
		}
		e := endpoint{Action: action, Method: method, BodyMode: "none"}
		e.Path, e.Problem = pathResult(path, constants)
		pathArg := offset + 1
		if call == "_post" {
			pathArg = 1
		}
		if len(args) > pathArg && strings.HasPrefix(strings.TrimSpace(args[pathArg]), "f") {
			e.Path, e.Problem = resolveFString(path, source[:loc[0]], constants)
		}
		inferArguments(&e, args)
		if call == "_post" && len(args) > 2 {
			// The supported positional helper sends its third argument as JSON.
			e.BodyMode = "object"
		}
		inferLocalBody(&e, args, source[:loc[0]])
		addEndpoint(result, e)
	}
	for _, loc := range dictRE.FindAllStringSubmatchIndex(source, -1) {
		args, _, ok := arguments(source, loc[1]-1)
		if !ok || len(args) < 2 {
			continue
		}
		method, mok := stringLiteral(args[0])
		path, pok := stringLiteral(args[1])
		if !mok || !pok || !isMethod(method) {
			continue
		}
		action := source[loc[2]:loc[3]]
		e := endpoint{Action: action, Method: method, BodyMode: "raw", Query: true}
		e.Path, e.Problem = pathResult(path, constants)
		if method == "GET" || method == "HEAD" {
			e.BodyMode = "none"
		}
		for _, arg := range args {
			if strings.Contains(arg, "binary=True") {
				e.Problem = "binary response requires local file artifact output; HTTP request itself is expressible"
			}
			if strings.Contains(arg, "multipart") {
				e.Problem = "multipart request body and local file input are not supported"
			}
		}
		if _, exists := result[action]; !exists {
			result[action] = e
		}
	}
	return result
}

func callAction(args []string) string {
	for _, arg := range args {
		key, value, found := strings.Cut(arg, "=")
		if found && strings.TrimSpace(key) == "action" {
			action, _ := stringLiteral(value)
			return action
		}
	}
	return ""
}
func addEndpoint(result map[string]endpoint, e endpoint) {
	if _, ok := result[e.Action]; ok {
		e.Problem = "multiple requests or conditional request shapes require manual conversion"
	}
	result[e.Action] = e
}
func precedingAction(source string) string {
	source = functionPrefix(source)
	matches := branchRE.FindAllStringSubmatch(source, -1)
	if len(matches) == 0 {
		return ""
	}
	return matches[len(matches)-1][1]
}
func inferArguments(e *endpoint, args []string) {
	for _, arg := range args {
		arg = strings.TrimSpace(arg)
		if strings.HasPrefix(arg, "params=") || strings.HasPrefix(arg, "query=") {
			e.Query = true
		}
		if strings.HasPrefix(arg, `params={"_method": "GET"}`) {
			e.FixedQuery = map[string]any{"_method": "GET"}
		}
		if strings.HasPrefix(arg, `params={"_method": "DELETE"}`) {
			e.FixedQuery = map[string]any{"_method": "DELETE"}
		}
		if strings.HasPrefix(arg, "json=") || strings.HasPrefix(arg, "body=") {
			e.BodyMode = "raw"
		}
		if strings.HasPrefix(arg, `json={"obj":`) {
			e.BodyMode = "obj"
		}
		if strings.Contains(arg, `params.get("items", [])`) {
			e.BodyMode = "items"
		}
	}
}
func pathResult(path string, constants map[string]string) (string, string) {
	if path == "" {
		return "", "path is not a static string"
	}
	value, err := resolvePath(path, constants)
	if err != nil {
		return "", err.Error()
	}
	return value, ""
}
func resolvePath(path string, constants map[string]string) (string, error) {
	var problem error
	result := bracesRE.ReplaceAllStringFunc(path, func(token string) string {
		key := token[1 : len(token)-1]
		if value, ok := constants[key]; ok {
			return value
		}
		if m := paramsRE.FindStringSubmatch(key); len(m) > 0 {
			return "{" + m[1] + "}"
		}
		// Ordinary catalog path parameters are accepted; unresolved uppercase
		// constants and Python expressions are not guessed.
		if regexp.MustCompile(`^[a-z][a-zA-Z0-9_]*$`).MatchString(key) {
			return token
		}
		problem = fmt.Errorf("unresolved path expression %s", key)
		return token
	})
	return result, problem
}
func isMethod(s string) bool {
	switch s {
	case "GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS":
		return true
	}
	return false
}

// arguments splits balanced call arguments while respecting string literals.
// This is intentionally not a Python interpreter: unsupported expressions remain gaps.
func arguments(source string, start int) ([]string, int, bool) {
	depth, quote, escape := 0, byte(0), false
	begin := start + 1
	var args []string
	for i := start; i < len(source); i++ {
		c := source[i]
		if quote != 0 {
			if escape {
				escape = false
			} else if c == '\\' {
				escape = true
			} else if c == quote {
				quote = 0
			}
			continue
		}
		if c == '\'' || c == '"' {
			quote = c
			continue
		}
		if c == '(' || c == '[' || c == '{' {
			depth++
		}
		if c == ')' || c == ']' || c == '}' {
			depth--
			if depth == 0 {
				args = append(args, strings.TrimSpace(source[begin:i]))
				return args, i + 1, true
			}
		}
		if c == ',' && depth == 1 {
			args = append(args, strings.TrimSpace(source[begin:i]))
			begin = i + 1
		}
	}
	return nil, 0, false
}
func stringLiteral(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "f") {
		s = s[1:]
	}
	if len(s) < 2 || (s[0] != '\'' && s[0] != '"') {
		return "", false
	}
	quote := s[0]
	for i := 1; i < len(s); i++ {
		if s[i] == '\\' {
			// Python escape semantics are outside this bounded literal parser.
			return "", false
		}
		if s[i] == quote {
			if strings.TrimSpace(s[i+1:]) != "" {
				return "", false
			}
			return s[1:i], true
		}
	}
	return "", false
}

type actionInfo struct{ File, Kind string }

func readActions(dir string) (map[string]actionInfo, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		return nil, err
	}
	actions := map[string]actionInfo{}
	for _, file := range files {
		if strings.HasPrefix(filepath.Base(file), "_") {
			continue
		}
		b, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		var doc struct {
			Input struct {
				Properties map[string]struct {
					Enum        []string `json:"enum"`
					Description string   `json:"description"`
				} `json:"properties"`
			} `json:"inputSchema"`
		}
		if err = yaml.Unmarshal(b, &doc); err != nil {
			return nil, err
		}
		property := doc.Input.Properties["action"]
		kinds := documentedKinds(property.Description)
		for _, action := range property.Enum {
			if action != "test" {
				actions[action] = actionInfo{File: filepath.Base(file), Kind: kinds[action]}
			}
		}
	}
	return actions, nil
}

// These literal per-action risk notes are part of the upstream tool contract.
// A POST endpoint is not made readonly merely because its name sounds like a query.
func documentedKinds(description string) map[string]string {
	result := map[string]string{}
	sections := regexp.MustCompile(`(?m)^[ \t]*-[ \t]+([a-zA-Z0-9_]+)[ \t]*$`).FindAllStringSubmatchIndex(description, -1)
	for i, section := range sections {
		end := len(description)
		if i+1 < len(sections) {
			end = sections[i+1][0]
		}
		if strings.Contains(description[section[1]:end], "风险提示: 只读查询接口") {
			result[description[section[2]:section[3]]] = "readonly"
		}
	}
	return result
}

// Resolve only explicit parameter/config aliases inside the current function.
// Unknown local computations are gaps, never invented required parameters.
func resolveFString(path, prefix string, constants map[string]string) (string, string) {
	scoped := localAliases(prefix, constants)

	for _, m := range bracesRE.FindAllStringSubmatch(path, -1) {
		if _, ok := scoped[m[1]]; !ok && !paramsRE.MatchString(m[1]) {
			return "", "unresolved f-string expression " + m[1]
		}
	}
	return pathResult(path, scoped)
}

func inferLocalBody(e *endpoint, args []string, prefix string) {
	prefix = functionPrefix(prefix)
	for _, arg := range args {
		if !strings.HasPrefix(strings.TrimSpace(arg), "json=") {
			continue
		}
		local := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(arg), "json="))
		if !regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`).MatchString(local) {
			continue
		}
		re := regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(local) + `\s*=\s*params\.get\(["']items["'],\s*\[\]\)`)
		if re.MatchString(prefix) {
			e.BodyMode = "items"
		}
	}
}
