package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type Rule struct {
	Algorithm  string   `json:"algorithm,omitempty"`
	ID         string   `json:"id"`
	Type       string   `json:"type"`
	Reason     string   `json:"reason"`
	Operations []string `json:"operations,omitempty"`
	Header     string   `json:"header,omitempty"`
	Path       string   `json:"path,omitempty"`
	Default    any      `json:"default,omitempty"`
	From       string   `json:"from,omitempty"`
	To         string   `json:"to,omitempty"`
}
type SemanticResult struct {
	ByteEqual     bool         `json:"byteEqual"`
	SemanticEqual bool         `json:"semanticEqual"`
	Differences   []Difference `json:"differences"`
	AppliedRules  []Rule       `json:"appliedRules"`
}

// Only transport metadata and documented tracing headers may be ignored.
// Authentication headers never enter this allowlist.
var nonsemanticHeaders = map[string]string{
	"accept":            "Both sides request the same JSON endpoint; response decoding is compared independently.",
	"user-agent":        "HTTP client identification does not change the modeled device operation.",
	"accept-language":   "Only the neutral wildcard language header emitted by Node fetch is ignored; concrete language preferences remain compared.",
	"accept-encoding":   "HTTP content encoding is decoded before the recorded JSON comparison.",
	"connection":        "Connection reuse is transport metadata.",
	"content-length":    "Body content is compared independently after JSON decoding.",
	"sec-fetch-mode":    "Node fetch transport metadata is absent from the Go HTTP client.",
	"x-request-id":      "Per-invocation tracing identifier carries no device operation input.",
	"x-engine-instance": "Reference gateway instance label is request correlation metadata.",
	"x-correlation-id":  "Tracing correlation identifier carries no device operation input.",
}

func defaultRules() []Rule {
	keys := make([]string, 0, len(nonsemanticHeaders))
	for header := range nonsemanticHeaders {
		keys = append(keys, header)
	}
	slices.Sort(keys)
	rules := make([]Rule, 0, len(keys))
	for _, header := range keys {
		rules = append(rules, Rule{ID: "global-" + header, Type: "ignore-header", Header: header, Reason: nonsemanticHeaders[header]})
	}
	return rules
}

func validateRules(rules []Rule) error {
	ids := map[string]bool{}
	for _, r := range rules {
		if strings.TrimSpace(r.ID) == "" || ids[r.ID] || strings.TrimSpace(r.Reason) == "" {
			return fmt.Errorf("rules require a unique id and factual reason")
		}
		ids[r.ID] = true
		if err := validateRule(r); err != nil {
			return fmt.Errorf("rule %s: %w", r.ID, err)
		}
	}
	return nil
}

func validateRule(r Rule) error {
	if r.Type != "signature-recompute" && r.Algorithm != "" {
		return fmt.Errorf("algorithm is only valid for signature-recompute")
	}
	if (r.Type == "json-string" || r.Type == "checked-duplicate") && strings.Contains(r.Path+r.From+r.To, "*") {
		return fmt.Errorf("whole-value rules require explicit paths without wildcards")
	}
	switch r.Type {
	case "signature-recompute":
		if !slices.Contains([]string{"huawei-sdk-hmac-sha256", "hress", "atrust-hmac-sha256", "onesig-hmac-sha1", "qingteng-sha1", "nsfocus-waf-v3", "tencent-tc3-hmac-sha256", "volcengine-hmac-sha256", "baidu-bce-v1", "ctyun-eop-hmac-sha256"}, r.Algorithm) || r.Header != "" || r.Path != "" || r.From != "" || r.To != "" || r.Default != nil {
			return fmt.Errorf("signature rule requires a supported algorithm only")
		}
	case "ignore-header":
		if nonsemanticHeaders[r.Header] == "" || r.Path != "" || r.From != "" || r.To != "" || r.Default != nil {
			return fmt.Errorf("only explicitly nonsemantic headers can be ignored")
		}
	case "proto3-default", "int64-string", "json-string", "absent-null":
		if r.Header != "" || r.From != "" || r.To != "" {
			return fmt.Errorf("scalar rules require only a path")
		}
		if err := validateScalarPath(r.Path); err != nil {
			return err
		}
		if r.Type == "proto3-default" {
			switch v := r.Default.(type) {
			case string:
				if v != "" {
					return fmt.Errorf("proto3 string default must be empty")
				}
			case bool:
				if v {
					return fmt.Errorf("proto3 boolean default must be false")
				}
			case json.Number:
				if v != "0" {
					return fmt.Errorf("proto3 numeric default must be zero")
				}
			case float64:
				if v != 0 {
					return fmt.Errorf("proto3 numeric default must be zero")
				}
			default:
				return fmt.Errorf("proto3 default must be a declared scalar zero value")
			}
		} else if r.Default != nil {
			return fmt.Errorf("integer rules cannot declare a default")
		}
	case "output-map", "checked-duplicate":
		if r.Path != "" || r.Header != "" || r.Default != nil || !outputPath(r.From) || !outputPath(r.To) || r.From == r.To {
			return fmt.Errorf("output-map requires distinct explicit output paths")
		}
		return validateOutputPointers(r.From, r.To)
	default:
		return fmt.Errorf("unknown semantic rule type %q", r.Type)
	}
	return nil
}

func outputPath(path string) bool { return path == "/output" || strings.HasPrefix(path, "/output/") }
func validateScalarPath(path string) error {
	if !outputPath(path) {
		return fmt.Errorf("scalar representation rules apply only to output; requests must retain their exact field types and presence")
	}
	parts := pointerParts(path)
	if len(parts) < 2 || parts[len(parts)-1] == "*" {
		return fmt.Errorf("declare each field explicitly")
	}
	for _, part := range parts {
		if part == "" {
			return fmt.Errorf("empty pointer segment")
		}
	}
	return nil
}

func compareSemantic(left, right any, rules []Rule, masks []Mask) (SemanticResult, error) {
	result := SemanticResult{AppliedRules: []Rule{}, Differences: []Difference{}}
	if err := validateVolatileMasks(masks); err != nil {
		return result, err
	}
	if err := validateRules(rules); err != nil {
		return result, err
	}
	a, err := json.Marshal(left)
	if err != nil {
		return result, err
	}
	b, err := json.Marshal(right)
	if err != nil {
		return result, err
	}
	result.ByteEqual = bytes.Equal(a, b)
	// Re-decode to keep exact decimal numbers and never mutate recorded evidence.
	var l, r any
	if err := decodeJSON(bytes.NewReader(a), &l); err != nil {
		return result, err
	}
	if err := decodeJSON(bytes.NewReader(b), &r); err != nil {
		return result, err
	}
	normalizeFormRequests(l)
	normalizeFormRequests(r)
	for _, rule := range rules {
		changed, err := applyRule(l, r, rule)
		if err != nil {
			return result, fmt.Errorf("rule %s: %w", rule.ID, err)
		}
		if changed {
			result.AppliedRules = append(result.AppliedRules, rule)
		}
	}
	result.Differences, err = compare(l, r, masks)
	result.SemanticEqual = err == nil && len(result.Differences) == 0
	return result, err
}

func applyRule(left, right any, r Rule) (bool, error) {
	switch r.Type {
	case "checked-duplicate":
		source, exists := atPointer(left, pointerParts(r.From))
		if !exists {
			return false, nil
		}
		target, exists := atPointer(right, pointerParts(r.To))
		if !exists {
			return false, fmt.Errorf("duplicate target is missing")
		}
		diffs, err := compare(source, target, nil)
		if err != nil || len(diffs) > 0 {
			return false, fmt.Errorf("duplicate values differ; all fields must match")
		}
		return true, removePointer(left, pointerParts(r.From))
	case "json-string":
		a, err := parseJSONString(left, r.Path)
		if err != nil {
			return false, err
		}
		b, err := parseJSONString(right, r.Path)
		return a || b, err
	case "signature-recompute":
		return false, fmt.Errorf("signature-recompute requires recorded bytes and fixture credentials")
	case "ignore-header":
		a := ignoreHeader(left, r.Header)
		b := ignoreHeader(right, r.Header)
		return a || b, nil
	case "output-map":
		return moveOutput(left, r.From, r.To)
	default:
		return scalarRule(left, right, pointerParts(r.Path), r), nil
	}
}

func parseJSONString(root any, path string) (bool, error) {
	parts := pointerParts(path)
	parent, ok := atPointer(root, parts[:len(parts)-1])
	if !ok {
		return false, nil
	}
	value, ok := childAt(parent, parts[len(parts)-1])
	if !ok {
		return false, nil
	}
	text, ok := value.(string)
	if !ok {
		return false, fmt.Errorf("json-string requires JSON text")
	}
	var decoded any
	if err := decodeJSON(strings.NewReader(text), &decoded); err != nil {
		return false, fmt.Errorf("json-string contains invalid JSON")
	}
	putChild(parent, parts[len(parts)-1], decoded)
	return true, nil
}

func ignoreHeader(value any, header string) bool {
	obj, _ := value.(map[string]any)
	requests, _ := obj["requests"].([]any)
	changed := false
	for _, request := range requests {
		req, _ := request.(map[string]any)
		headers, _ := req["headers"].(map[string]any)
		if value, ok := headers[header]; ok {
			if header == "accept-language" && !neutralLanguage(value) {
				continue
			}
			delete(headers, header)
			changed = true
		}
	}
	return changed
}

func scalarRule(left, right any, parts []string, r Rule) bool {
	if len(parts) == 0 {
		return false
	}
	if parts[0] == "*" {
		a, aok := left.([]any)
		b, bok := right.([]any)
		if !aok || !bok {
			return false
		}
		changed := false
		for i := 0; i < min(len(a), len(b)); i++ {
			if scalarRule(a[i], b[i], parts[1:], r) {
				changed = true
			}
		}
		return changed
	}
	a, aok := childAt(left, parts[0])
	b, bok := childAt(right, parts[0])
	if len(parts) > 1 {
		if !aok || !bok {
			return false
		}
		return scalarRule(a, b, parts[1:], r)
	}
	if r.Type == "proto3-default" {
		if !aok && bok && equalScalar(b, r.Default) {
			return putChild(left, parts[0], r.Default)
		}
		if aok && !bok && equalScalar(a, r.Default) {
			return putChild(right, parts[0], r.Default)
		}
		return false
	}
	if r.Type == "absent-null" {
		if !aok && bok && b == nil {
			return putChild(left, parts[0], nil)
		}
		if aok && !bok && a == nil {
			return putChild(right, parts[0], nil)
		}
		return false
	}
	if !aok || !bok {
		return false
	}
	x, xok := integerValue(a)
	y, yok := integerValue(b)
	if !xok || !yok || x != y {
		return false
	}
	_, as := a.(string)
	_, bs := b.(string)
	if as == bs {
		return false
	}
	putChild(left, parts[0], json.Number(x))
	putChild(right, parts[0], json.Number(y))
	return true
}

func integerValue(value any) (string, bool) {
	var text string
	switch v := value.(type) {
	case string:
		text = v
	case json.Number:
		text = string(v)
	default:
		return "", false
	}
	n, err := strconv.ParseInt(text, 10, 64)
	if err != nil || strconv.FormatInt(n, 10) != text {
		return "", false
	}
	return text, true
}

func neutralLanguage(value any) bool {
	values, ok := value.([]any)
	return ok && len(values) == 1 && values[0] == "*"
}
func authenticationPath(parts []string) bool {
	for _, part := range parts {
		key := strings.ToLower(strings.NewReplacer("-", "", "_", "").Replace(part))
		for _, marker := range []string{"password", "passwd", "secret", "token", "authorization", "cookie", "signature", "apikey", "credential"} {
			if strings.Contains(key, marker) {
				return true
			}
		}
		if key == "sign" || key == "hmac" || key == "username" {
			return true
		}
	}
	return false
}

// Volatile masks are narrower than normalization rules: never hide a route,
// credential, signature, arbitrary business value, or response structure.
func validateVolatileMasks(masks []Mask) error {
	for _, mask := range masks {
		p := pointerParts(mask.Path)
		if !volatileRequestPath(p) || authenticationPath(p) {
			return fmt.Errorf("mask may only cover explicit request timestamps or nonces, never authentication, routing or output")
		}
	}
	return nil
}
func volatileRequestPath(p []string) bool {
	if len(p) < 4 || p[0] != "requests" {
		return false
	}
	if p[1] != "*" {
		if n, err := strconv.Atoi(p[1]); err != nil || n < 0 {
			return false
		}
	}
	switch p[2] {
	case "headers":
		return len(p) == 5 && p[4] == "0" && slices.Contains([]string{"x-ca-nonce", "x-ca-timestamp", "x-timestamp"}, p[3])
	case "query":
		return len(p) == 5 && p[4] == "0" && slices.Contains([]string{"nonce", "timestamp"}, p[3])
	case "body":
		return len(p) == 4 && slices.Contains([]string{"nonce", "timestamp"}, p[3])
	}
	return false
}
