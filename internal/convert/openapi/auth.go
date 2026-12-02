package openapi

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/JimWen/secfabric/internal/convert"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

type authPlan struct {
	key        string
	auth       pkgspec.Auth
	properties map[string]any
	required   []string
}

func security(d document, op map[string]any) (authPlan, error) {
	value, ok := op["security"]
	if !ok {
		value = d["security"]
	}
	requirements, _ := value.([]any)
	if len(requirements) == 0 {
		return authPlan{key: "none", auth: pkgspec.Auth{Type: "none"}}, nil
	}
	if len(requirements) != 1 {
		return authPlan{}, unsupported(convert.Auth, "alternative or optional authentication cannot be represented by one connector")
	}
	requirement, _ := requirements[0].(map[string]any)
	if len(requirement) != 1 {
		return authPlan{}, unsupported(convert.Auth, "combined authentication schemes require manual composition")
	}
	name := keys(requirement)[0]
	scopes, _ := requirement[name].([]any)
	if len(scopes) > 0 {
		return authPlan{}, unsupported(convert.Auth, "scoped authentication is unsupported")
	}
	scheme, err := d.resolve(obj(obj(obj(d, "components"), "securitySchemes"), name))
	if err != nil {
		return authPlan{}, err
	}
	p := authPlan{properties: map[string]any{}}
	switch str(scheme, "type") {
	case "http":
		switch strings.ToLower(str(scheme, "scheme")) {
		case "basic":
			p.auth = pkgspec.Auth{Type: "basic", Basic: pkgspec.BasicAuth{Username: "${config.username}", Password: "${secret.password}"}}
			p.properties["username"] = pkgspec.Schema{"type": "string"}
			p.properties["password"] = secretField()
			p.required = []string{"username", "password"}
		case "bearer":
			p.auth = pkgspec.Auth{Type: "bearer", Bearer: pkgspec.BearerAuth{Token: "${secret.token}"}}
			p.properties["token"] = secretField()
			p.required = []string{"token"}
		default:
			return p, unsupported(convert.Auth, "HTTP authentication scheme is unsupported")
		}
	case "apiKey":
		where, name := str(scheme, "in"), str(scheme, "name")
		if (where != "header" && where != "query") || name == "" {
			return p, unsupported(convert.Auth, "only header and query API keys are supported")
		}
		p.auth = pkgspec.Auth{Type: "apikey", APIKey: pkgspec.APIKeyAuth{In: where, Name: name, Value: "${secret.api_token}"}}
		p.properties["api_token"] = secretField()
		p.required = []string{"api_token"}
	default:
		return p, unsupported(convert.Auth, fmt.Sprintf("authentication type %q is unsupported", str(scheme, "type")))
	}
	raw, _ := json.Marshal(scheme)
	p.key = string(raw)
	return p, nil
}

func secretField() pkgspec.Schema {
	return pkgspec.Schema{"type": "string", "x-sf-secret": true, "x-sf-input": "password"}
}
func applyAuth(p *pkgspec.Package, auth authPlan) {
	p.Connector.Auth = auth.auth
	properties := obj(p.Connector.Credentials, "properties")
	for k, v := range auth.properties {
		properties[k] = v
	}
	required := []string{"base_url"}
	required = append(required, auth.required...)
	p.Connector.Credentials["required"] = required
}
