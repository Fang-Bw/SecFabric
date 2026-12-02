package flocks

import (
	"encoding/json"
	"strings"

	"github.com/JimWen/secfabric/internal/pkgspec"
)

func builtinOperation(p *pkgspec.Package, o *pkgspec.Operation, e endpoint, plugin string) {
	if e.NoAuth {
		o.Auth = "none"
	}
	if e.StaticBody != nil {
		o.Request.Body = e.StaticBody
	}
	if e.BodyDefaults != nil {
		encoded, _ := json.Marshal(e.BodyDefaults)
		o.Request.Body = "${mergeObjects(" + string(encoded) + ", input.body)}"
	}
	if plugin == "ngtip-v5-1-5" && strings.HasPrefix(e.Path, "/tip/") {
		o.Auth = "none"
		if !e.NoAuth && e.Method == "GET" {
			o.Request.Query = map[string]any{"$expr": "mergeObjects(input.query, {'apikey': secret.platform_apikey})"}
		}
		if !e.NoAuth && e.Method != "GET" {
			o.Request.Body = "${mergeObjects(has(input.body) ? input.body : {}, {'apikey': secret.platform_apikey})}"
		}
	}
	if template, ok := p.Connector.Templates["builtin_auth"]; ok {
		// Keep auth query declarations on the operation so replacing a whole
		// connector in the manual layer cannot discard a required template.
		query := map[string]any{}
		for k, value := range e.FixedQuery {
			query[k] = value
		}
		for k, value := range template.Query {
			query[k] = value
		}
		o.Request.Query = query
		if e.Query {
			o.Request.Query = map[string]any{"$expr": "mergeObjects(input.query, " + builtinQueryExpression(query) + ")"}
		}
	}
	if plugin == "sangfor-edr-webcli" {
		o.Request.Headers = map[string]any{"Cookie": "${secret.cookie}"}
	}
	// A bracket expression is required for NGSOC's hyphenated REST parameters.
	o.Request.Path = bracesRE.ReplaceAllStringFunc(e.Path, func(token string) string { return "${input['" + token[1:len(token)-1] + "']}" })
	if strings.Contains(e.Path, "?") {
		o.Request.Path = strings.SplitN(o.Request.Path, "?", 2)[0]
	}
	if plugin == "qingteng-v3-4-1-66" && e.Method != "GET" {
		o.Request.Body = "${has(input.body) ? input.body : {}}"
	}
}
func builtinCase(p *pkgspec.Package, o pkgspec.Operation, e endpoint, plugin string, c pkgspec.TestCase) pkgspec.TestCase {
	// Keep the generic request-shape fixture, replacing hub-specific auth mocks.
	last := c.Mock[len(c.Mock)-1]
	if e.BodyDefaults != nil {
		last.Match.BodyJSON = e.BodyDefaults
	}
	last.Match.Headers = map[string]any{}
	last.Match.Cookies = nil
	if p.Connector.Auth.Type == "apikey" {
		a := p.Connector.Auth.APIKey
		if a.In == "header" {
			last.Match.Headers[a.Name] = "fake-conversion-secret"
		}
		if a.In == "query" {
			last.Match.Query = map[string]any{a.Name: "fake-conversion-secret"}
		}
	}
	if e.NoAuth {
		last.Match.Query = nil
		last.Match.Headers = map[string]any{}
	}
	if plugin == "ngtip-v5-1-5" && strings.HasPrefix(e.Path, "/tip/") && e.Method != "GET" {
		last.Match.Query = nil
		last.Match.BodyJSON = map[string]any{"apikey": "fake-conversion-secret"}
	}
	if p.Connector.Auth.Type == "sign" {
		last.Match.Headers["Authorization"] = map[string]any{"exists": true}
	}
	c.Mock = nil
	switch plugin {
	case "tdp-v3-3-10", "onesec-v2-8-2", "onesig-v2-5-3":
		last.Match.Query["sign"] = map[string]any{"exists": true}
	case "skyeye-v4-0-14-0-sp2":
		last.Match.Query = map[string]any{"csrf_token": "fake-conversion-secret"}
	case "sangfor-edr-webcli":
		last.Match.Query = map[string]any{"s": "fake-conversion-secret"}
	case "sangfor-sip-v92":
		c.Mock = append(c.Mock, pkgspec.MockRule{Match: pkgspec.MockMatch{Method: "POST", Path: "/sangforinter/v1/auth/party/login"}, Respond: pkgspec.MockResponse{Status: 200, Body: map[string]any{"code": 0, "data": map[string]any{"token": "fake-session-token"}}}})
		last.Match.Query = map[string]any{"token": "fake-session-token"}
	case "qingteng-v3-4-1-66":
		c.Mock = append(c.Mock, pkgspec.MockRule{Match: pkgspec.MockMatch{Method: "POST", Path: "/v1/api/auth"}, Respond: pkgspec.MockResponse{Status: 200, Body: map[string]any{"code": 0, "data": map[string]any{"signKey": "fake-sign-key", "jwt": "fake-session-token", "comId": "fake-com-id"}}}})
		last.Match.Headers["Authorization"] = "Bearer fake-session-token"
		last.Match.Headers["sign"] = map[string]any{"exists": true}
	case "sangfor-af-v8-0-106":
		c.Mock = loginMocks(plugin)
		last.Match.Cookies = map[string]any{"token": "fake-session-token"}
	}
	c.Mock = append(c.Mock, last)
	return c
}
