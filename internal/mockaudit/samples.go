package mockaudit

import (
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"maps"
	"regexp"
	"strings"
)

var capField = regexp.MustCompile(`^\$\{cap\.([a-zA-Z0-9_]+)\}$`)

// Only invert direct field forwarding, never arbitrary CEL. This lets a readonly
// wrapper use its existing operation fixture without inventing device IDs.
func operationSample(p *pkgspec.Package, id string) (pkgspec.TestCase, bool) {
	b, ok := runner.Binding(p, id)
	if !ok || len(b.Steps) != 1 {
		return pkgspec.TestCase{}, false
	}
	step := b.Steps[0]
	for _, c := range p.Cases {
		if c.Operation != step.Operation || !c.Expect.Success {
			continue
		}
		input := projectedInput(step.Input, c.Input)
		def, _ := p.Capability(id)
		if _, err := runner.Input(def, input); err != nil {
			continue
		}
		c.Name = "operation input: " + c.Name
		c.Input = input
		return c, true
	}
	return pkgspec.TestCase{}, false
}
func projectedInput(binding, operation map[string]any) map[string]any {
	if binding["$expr"] == "cap" {
		return maps.Clone(operation)
	}
	input := map[string]any{}
	for key, value := range binding {
		source, _ := value.(string)
		match := capField.FindStringSubmatch(source)
		if len(match) == 2 && operation[key] != nil {
			input[match[1]] = operation[key]
		}
	}
	return input
}

// Authored audit inputs reuse reserved test targets and simulator object facts
// already exercised by internal/mock/r12c_test.go and the qingteng mock tests.
// They are input recipes only: no responses, package maps or simulator changes.
func builtinSample(p *pkgspec.Package, id string) (pkgspec.TestCase, bool) {
	input := map[string]any{"reason": "fake audit lifecycle"}
	source := "audit reserved target"
	switch id {
	case "network.block_ip", "network.unblock_ip":
		input["ip"] = "192.0.2.223"
	case "network.address_group.add_member", "network.address_group.remove_member":
		input["group"], input["member"] = "story-deny", "192.0.2.223"
		if strings.HasPrefix(p.Metadata.Name, "chaitin-safeline") {
			input["group"] = "17"
		}
		source = "audit scenario: internal/mock/r12c_test.go"
	case "network.session.block":
		maps.Copy(input, map[string]any{"ip": "203.0.113.66", "destination": "10.20.0.10", "protocol": 6, "sourcePort": 45100, "destinationPort": 443})
		source = "audit scenario: internal/mock/r12c_test.go"
	case "identity.session.kickout":
		input["account"] = "sf-user-10"
		source = "audit scenario: internal/mock/r12c_test.go"
	case "host.isolate", "host.release", "endpoint.scan", "host.isolation.read":
		input["host"] = "10.20.0.10"
		source = "audit scenario: internal/mock/r12c_test.go"
		if p.Metadata.Name == "qingteng-hids-v3-4" {
			input["host"] = "192.0.2.41"
			source = "audit scenario: internal/mock/vendors/hids/qingteng/qingteng_test.go"
		}
		if id == "host.isolate" {
			input["mode"] = "network"
		}
		if id == "host.isolation.read" {
			delete(input, "reason")
		}
	default:
		return pkgspec.TestCase{}, false
	}
	return pkgspec.TestCase{Name: source, Input: input}, true
}

// These fake session values are the registered mocks' own bootstrap contracts
// (vendors/firewall/topsec/protocol and vendors/waf/venus/maf), not device tokens.
func syntheticSecrets(p *pkgspec.Package) map[string]any {
	secret := map[string]any{}
	properties, _ := p.Connector.Credentials["properties"].(map[string]any)
	for key, value := range properties {
		field, _ := value.(map[string]any)
		if field["x-sf-secret"] == true {
			secret[key] = credential
		}
	}
	if _, exists := secret["username"]; exists {
		secret["username"] = "demo"
	}
	switch {
	case strings.HasPrefix(p.Metadata.Name, "topsec-"):
		maps.Copy(secret, map[string]any{"aes_key": "fake-key-16bytes", "aes_iv": "fake-iv--16bytes", "session_token": credential + "-token-0", "session_secret": credential + "-session", "cookie": "SESSID=" + credential + "-sid", "user_mark": "demo"})
	case p.Metadata.Name == "venus-maf":
		secret["authorization"] = credential + "-session"
	}
	return secret
}
