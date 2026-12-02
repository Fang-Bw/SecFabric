package convert

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

// NewGeneratedCase creates a request-shape fixture for stateless built-in auth.
// Session and signature providers must supply their own independently checked fixtures.
func NewGeneratedCase(p *pkgspec.Package, op pkgspec.Operation, input map[string]any, response pkgspec.MockResponse) (pkgspec.TestCase, error) {
	c := pkgspec.TestCase{Name: "generated " + op.ID, Operation: op.ID, Input: input, Tags: []string{"generated"}, Config: map[string]any{"base_url": "http://mock"}, Secret: map[string]any{}, Expect: pkgspec.Expect{Success: true, Assert: "result.status >= 200 && result.status < 300"}}
	properties, _ := p.Connector.Credentials["properties"].(map[string]any)
	for key, raw := range properties {
		property, _ := raw.(map[string]any)
		value, ok := property["default"]
		if !ok {
			value = "fake-" + key
		}
		if property["x-sf-secret"] == true {
			c.Secret[key] = value
		} else {
			c.Config[key] = value
		}
	}
	vars := map[string]any{"input": input, "config": c.Config, "secret": c.Secret, "op": map[string]any{"params": op.Request.Params}}
	engine := expr.New(expr.Options{})
	path, err := caseValue(engine, op.Request.Path, vars, true)
	if err != nil {
		return c, err
	}
	match := pkgspec.MockMatch{Method: op.Request.Method, Path: fmt.Sprint(path), Headers: map[string]any{}, Query: map[string]any{}}
	if err = caseFields(engine, op.Request.Headers, vars, match.Headers); err != nil {
		return c, err
	}
	if err = caseFields(engine, op.Request.Query, vars, match.Query); err != nil {
		return c, err
	}
	if op.Request.Body != nil {
		match.BodyJSON, err = caseValue(engine, op.Request.Body, vars, false)
		if err != nil {
			return c, err
		}
	}
	if err = caseAuth(engine, p.Connector.Auth, vars, &match); err != nil {
		return c, err
	}
	c.Mock = []pkgspec.MockRule{{Match: match, Respond: response}}
	return c, nil
}

func caseValue(engine *expr.Engine, value any, vars map[string]any, path bool) (any, error) {
	compiled, err := engine.Value(expr.Request, value, path)
	if err != nil {
		return nil, err
	}
	return compiled.Eval(context.Background(), vars)
}
func caseFields(engine *expr.Engine, source map[string]any, vars, target map[string]any) error {
	for key, template := range source {
		value, err := caseValue(engine, template, vars, false)
		if err != nil {
			return err
		}
		if value != nil {
			target[key] = value
		}
	}
	return nil
}
func caseAuth(engine *expr.Engine, auth pkgspec.Auth, vars map[string]any, match *pkgspec.MockMatch) error {
	switch auth.Type {
	case "none":
		return nil
	case "basic":
		username, err := caseValue(engine, auth.Basic.Username, vars, false)
		if err != nil {
			return err
		}
		password, err := caseValue(engine, auth.Basic.Password, vars, false)
		if err != nil {
			return err
		}
		match.Headers["Authorization"] = "Basic " + base64.StdEncoding.EncodeToString([]byte(fmt.Sprint(username)+":"+fmt.Sprint(password)))
	case "bearer":
		token, err := caseValue(engine, auth.Bearer.Token, vars, false)
		if err != nil {
			return err
		}
		match.Headers["Authorization"] = "Bearer " + fmt.Sprint(token)
	case "apikey":
		value, err := caseValue(engine, auth.APIKey.Value, vars, false)
		if err != nil {
			return err
		}
		if auth.APIKey.In == "header" {
			match.Headers[auth.APIKey.Name] = value
		} else {
			match.Query[auth.APIKey.Name] = value
		}
	default:
		return fmt.Errorf("generated authentication fixture must be provider-specific for %s", auth.Type)
	}
	return nil
}
