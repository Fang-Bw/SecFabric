package flocks

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"sigs.k8s.io/yaml"
)

func generatedCase(p *pkgspec.Package, o pkgspec.Operation, e endpoint, name string) pkgspec.TestCase {
	config, secret := sampleCredentials(p)
	input := map[string]any{"query": map[string]any{}, "body": map[string]any{}}
	path := e.Path
	for _, m := range bracesRE.FindAllStringSubmatch(e.Path, -1) {
		input[m[1]] = "sample"
		path = strings.ReplaceAll(path, m[0], "sample")
	}
	if e.BodyMode == "items" {
		input["body"] = []any{}
	}
	if u, err := url.Parse(path); err == nil {
		path = u.Path
	}
	match := pkgspec.MockMatch{Method: e.Method, Path: path, Headers: map[string]any{}}
	response := any(map[string]any{"code": 0, "data": map[string]any{}})
	switch p.Connector.Auth.Type {
	case "apikey":
		a := p.Connector.Auth.APIKey
		match.Headers[a.Name] = "fake-conversion-secret"
		if strings.Contains(name, "muyun") {
			match.Headers["Cookie"] = "API-Token=fake-conversion-secret"
			match.BodyJSON = map[string]any{"jsonrpc": "2.0", "method": e.Action, "params": map[string]any{}}
			response = map[string]any{"jsonrpc": "2.0", "result": map[string]any{}}
		}
	case "sign":
		match.Headers = map[string]any{"X-Ca-Key": "fake-conversion-secret", "X-Ca-Nonce": map[string]any{"exists": true}, "X-Ca-TimeStamp": map[string]any{"exists": true}, "X-Ca-Sign": map[string]any{"exists": true}}
	case "session":
		match.Cookies = map[string]any{"token": "fake-session-token"}
		if strings.HasPrefix(name, "360-fw") {
			match.Cookies = nil
			match.Headers["Authorization"] = "fake-session-token"
		}
		if strings.HasPrefix(name, "360-waf") {
			match.Headers["Cookie"] = "username=fake-conversion-secret; token=fake-session-token; fromrootvsys=1; role=admin; vsysId=0"
		}
		if strings.HasPrefix(name, "onesig") {
			match.Cookies = map[string]any{"SID": "fake-session-token"}
			response = map[string]any{"responseCode": 0, "data": map[string]any{}}
		}

	}
	if strings.HasPrefix(name, "huorong") || strings.HasPrefix(name, "huaweicloud") {
		match.Headers = map[string]any{"Authorization": map[string]any{"exists": true}}
		if strings.HasPrefix(name, "huaweicloud") {
			match.Headers["X-Sdk-Date"] = map[string]any{"exists": true}
		}
	}
	if e.BodyMode == "obj" {
		match.BodyJSON = map[string]any{"obj": map[string]any{}}
	}
	if e.BodyMode == "object" {
		match.BodyJSON = map[string]any{}
	}
	if e.BodyMode == "secgate" {
		parts := strings.SplitN(e.Action, ".", 2)
		match.BodyJSON = []any{map[string]any{"head": map[string]any{"module": parts[0], "function": parts[1], "page_index": 1, "page_size": 20}, "body": map[string]any{}}}
		match.Cookies["PHPSESSID"] = "fake-php-session"
		response = map[string]any{"success": true, "result": map[string]any{}}
	}
	c := pkgspec.TestCase{Name: "request shape: " + o.ID, Operation: o.ID, Tags: []string{"generated"}, Config: config, Secret: secret, Input: input, Expect: pkgspec.Expect{Success: true, Assert: "result.status == 200"}}
	if p.Connector.Auth.Type == "session" {
		c.Mock = append(c.Mock, loginMocks(name)...)
	}
	c.Mock = append(c.Mock, pkgspec.MockRule{Match: match, Respond: pkgspec.MockResponse{Status: 200, Body: response}})
	return c
}
func sampleCredentials(p *pkgspec.Package) (map[string]any, map[string]any) {
	config, secret := map[string]any{"base_url": "http://mock.invalid", "tls_verify": true}, map[string]any{}
	for key, raw := range p.Connector.Credentials["properties"].(map[string]any) {
		field := raw.(map[string]any)
		if field["x-sf-secret"] == true {
			secret[key] = "fake-conversion-secret"
			continue
		}
		if value, ok := field["default"]; ok {
			config[key] = value
			continue
		}
		if key != "base_url" {
			config[key] = "sample"
		}
	}
	return config, secret
}
func loginMock(name string) pkgspec.MockRule {
	if strings.HasPrefix(name, "secgate3600") {
		return pkgspec.MockRule{Match: pkgspec.MockMatch{Method: "POST", Path: "/v1.0/login", BodyJSON: map[string]any{"username": "fake-conversion-secret", "password": "fake-conversion-secret"}}, Respond: pkgspec.MockResponse{Status: 200, Headers: map[string]string{"Set-Cookie": "PHPSESSID=fake-php-session; Path=/; HttpOnly"}, Body: map[string]any{"success": true, "result": map[string]any{"token": "fake-session-token"}}}}
	}
	return pkgspec.MockRule{Match: pkgspec.MockMatch{Method: "POST", Path: "/api/v1/namespaces/public/login", BodyJSON: map[string]any{"name": "fake-conversion-secret", "password": "fake-conversion-secret"}}, Respond: pkgspec.MockResponse{Status: 200, Body: map[string]any{"code": 0, "data": map[string]any{"loginResult": map[string]any{"token": "fake-session-token"}}}}}
}

// selectProbe retains only the referenced action, never source test labels,
// tags, payloads or expected values. All input values are authored placeholders.
func selectProbe(dir string, p *pkgspec.Package, operations map[string]string) error {
	var doc struct {
		Connectivity struct{ Params struct{ Action string } }
	}
	data, err := os.ReadFile(filepath.Join(dir, "_test.yaml"))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err == nil {
		if err = yaml.Unmarshal(data, &doc); err != nil {
			return err
		}
	}
	id := operations[doc.Connectivity.Params.Action]
	op, found := p.Operation(id)
	if !found || op.Kind != "readonly" {
		id = ""
		for _, op := range p.Operations {
			if op.Kind == "readonly" {
				id = op.ID
				break
			}
		}
	}
	if id == "" {
		return fmt.Errorf("no readonly operation available for probe")
	}
	p.Probe = pkgspec.Probe{Operation: id, Input: generatedProbeInput(p, id), Assert: "result.status >= 200 && result.status < 300"}
	return nil
}
func generatedProbeInput(p *pkgspec.Package, operation string) map[string]any {
	for _, c := range p.Cases {
		if c.Operation == operation {
			return c.Input
		}
	}
	return map[string]any{}
}

// Public half of the intentionally insecure development vector key; generated
// cases exercise RSA request construction, never a real device credential.
const generatedRSAPublicKey = `-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA2qgKnfn7/IrXN2LgxOeH
AKjTbto9DPQRxdJx0U1nERbSFPaMKm/N38p3YGJqWSEJ0hjB/w96xfuNZiG5FfcG
yaEohHLx8NvHSpDyHiJVAW4LRKwkQcnz55g7v7M/j8HNkh8bdh2J66Yt+lg9E+5g
7vxp4+XMil9USDxmDudOWJZdJaPKRuHxDLcLgHG9cQcyajOi5N+3r7VEWZxGLrT9
RQk+gHSS+HmyAvMmDyQ76lmNchsjLTzO9l0TUcBpqxvoYaZFRQYi125rUyAfm7SK
WChPJxjNO2Mc+ErUda+RtbpKdUO14Abt7rD/UjlDaU0LJ66/0/Z3bQIN3kux85Xn
dwIDAQAB
-----END PUBLIC KEY-----
`

func loginMocks(name string) []pkgspec.MockRule {
	if strings.HasPrefix(name, "360-fw") {
		return []pkgspec.MockRule{{Match: pkgspec.MockMatch{Method: "POST", Path: "/login", BodyJSON: map[string]any{"user": "fake-conversion-secret", "pwd": "fake-conversion-secret"}}, Respond: pkgspec.MockResponse{Status: 200, Body: map[string]any{"result": true, "authorization": "fake-session-token"}}}}
	}
	if strings.HasPrefix(name, "360-waf") {
		return []pkgspec.MockRule{{Match: pkgspec.MockMatch{Method: "POST", Path: "/rest/api/login", BodyJSON: map[string]any{"lang": "zh_CN", "username": "ZmFrZS1jb252ZXJzaW9uLXNlY3JldA==", "password": "ZmFrZS1jb252ZXJzaW9uLXNlY3JldA=="}}, Respond: pkgspec.MockResponse{Status: 200, Body: map[string]any{"success": true, "result": []any{map[string]any{"token": "fake-session-token", "fromrootvsys": 1, "role": "admin", "vsysId": 0}}}}}}
	}
	if strings.HasPrefix(name, "onesig") {
		return oneSIGLoginMocks(strings.Contains(name, "20250710"))
	}
	return []pkgspec.MockRule{loginMock(name)}
}
func oneSIGLoginMocks(legacy bool) []pkgspec.MockRule {
	rules := []pkgspec.MockRule{{Match: pkgspec.MockMatch{Method: "GET", Path: "/v3/captcha", Query: map[string]any{"lang": "zh"}}, Respond: pkgspec.MockResponse{Status: 200, Body: map[string]any{"responseCode": 0, "data": map[string]any{"enableCaptcha": false, "enableTotp": false}}}}}
	if !legacy {
		rules = append(rules, pkgspec.MockRule{Match: pkgspec.MockMatch{Method: "GET", Path: "/v3/pubkey", Query: map[string]any{"lang": "zh"}}, Respond: pkgspec.MockResponse{Status: 200, Body: map[string]any{"responseCode": 0, "data": map[string]any{"pubkey": generatedRSAPublicKey}}}})
	}
	login := pkgspec.MockRule{Match: pkgspec.MockMatch{Method: "POST", Path: "/v3/login", Query: map[string]any{"lang": "zh"}}, Respond: pkgspec.MockResponse{Status: 200, Headers: map[string]string{"Set-Cookie": "SID=fake-session-token; Path=/; HttpOnly"}, Body: map[string]any{"responseCode": 0}}}
	login.Match.BodyJSON = map[string]any{"username": "sample"}
	if legacy {
		login.Match.BodyJSON = map[string]any{"username": "sample", "password": "fake-conversion-secret"}
	}
	rules = append(rules, login)
	return rules
}
