package device

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/schema"
	"github.com/JimWen/secfabric/internal/secret"
	js "github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

var labelKey = regexp.MustCompile(`^[a-z0-9]([a-z0-9._-]{0,61}[a-z0-9])?$`)

func validateLabels(values map[string]string) error {
	if len(values) > 64 {
		return auth.Invalid("At most 64 labels are allowed")
	}
	for key, value := range values {
		if !labelKey.MatchString(key) || utf8.RuneCountInString(value) > 128 {
			return auth.Invalid("Label keys must be lowercase identifiers; values must not exceed 128 characters")
		}
	}
	return nil
}

type credentialField struct {
	secret   bool
	children map[string]*credentialField
}

func credentialFields(spec, root map[string]any, depth int) map[string]*credentialField {
	out := map[string]*credentialField{}
	if depth > 32 {
		return out
	}
	if ref, ok := spec["$ref"].(string); ok && strings.HasPrefix(ref, "#/") {
		mergeFields(out, credentialFields(localRef(root, ref), root, depth+1))
	}
	props, _ := spec["properties"].(map[string]any)
	for name, value := range props {
		child, ok := value.(map[string]any)
		if !ok {
			continue
		}
		mergeFields(out, map[string]*credentialField{name: {secret: isSecret(child, root, depth+1), children: credentialFields(child, root, depth+1)}})
	}
	for _, kind := range []string{"allOf", "oneOf", "anyOf"} {
		mergeBranches(out, spec[kind], root, depth+1)
	}
	return out
}

// An annotation on a referenced or combined schema is still a secret boundary.
func isSecret(spec, root map[string]any, depth int) bool {
	if depth > 32 {
		return true
	} // fail closed for recursive credential definitions
	if spec["x-sf-secret"] == true {
		return true
	}
	if ref, ok := spec["$ref"].(string); ok && strings.HasPrefix(ref, "#/") && isSecret(localRef(root, ref), root, depth+1) {
		return true
	}
	for _, name := range []string{"allOf", "anyOf", "oneOf"} {
		if secretBranch(spec[name], root, depth+1) {
			return true
		}
	}
	return false
}
func secretBranch(value any, root map[string]any, depth int) bool {
	branches, _ := value.([]any)
	for _, branch := range branches {
		child, _ := branch.(map[string]any)
		if isSecret(child, root, depth) {
			return true
		}
	}
	return false
}
func localRef(root map[string]any, ref string) map[string]any {
	return schema.LocalReference(root, ref)
}
func mergeBranches(out map[string]*credentialField, value any, root map[string]any, depth int) {
	branches, _ := value.([]any)
	for _, branch := range branches {
		if spec, ok := branch.(map[string]any); ok {
			mergeFields(out, credentialFields(spec, root, depth))
		}
	}
}
func mergeFields(out, other map[string]*credentialField) {
	for name, field := range other {
		if existing := out[name]; existing != nil {
			existing.secret = existing.secret || field.secret
			mergeFields(existing.children, field.children)
		} else {
			out[name] = field
		}
	}
}
func prepare(spec pkgspec.Schema, config, updates, previous map[string]any) (map[string]any, map[string]any, error) {
	if err := schema.CredentialPaths(spec); err != nil {
		return nil, nil, auth.Invalid("Package credential secret locations are unsupported")
	}
	fields := credentialFields(spec, spec, 0)
	if err := checkConfig(config, fields); err != nil {
		return nil, nil, err
	}
	secrets := clone(previous)
	if err := patchSecrets(secrets, updates, fields); err != nil {
		return nil, nil, err
	}
	combined := clone(config)
	mergeObject(combined, secrets)
	value, err := schema.Defaults(spec, combined)
	if err != nil {
		return nil, nil, auth.Invalid("Device credentials are invalid")
	}
	clearDefaults(value.(map[string]any), updates)
	compiled, err := schema.Compile(spec)
	if err != nil {
		return nil, nil, auth.Invalid("Package credential schema is invalid")
	}
	if err = compiled.Validate(value); err != nil {
		return nil, nil, credentialError(err)
	}
	public, sealed := split(value.(map[string]any), fields)
	return public, sealed, nil
}
func credentialError(err error) error {
	fields := map[string]string{}
	var failure *js.ValidationError
	if errors.As(err, &failure) {
		validationFields(failure, fields)
	}
	return &auth.Error{Status: 400, Code: "SF_CREDENTIAL_SCHEMA", Message: "Device credentials failed schema validation", Details: map[string]any{"fields": fields}}
}
func validationFields(failure *js.ValidationError, fields map[string]string) {
	if missing, ok := failure.ErrorKind.(*kind.Required); ok {
		for _, name := range missing.Missing {
			fields[strings.Join(append(append([]string{}, failure.InstanceLocation...), name), ".")] = "schema.invalid"
		}
	} else if len(failure.Causes) == 0 {
		fields[strings.Join(failure.InstanceLocation, ".")] = "schema.invalid"
	}
	for _, cause := range failure.Causes {
		validationFields(cause, fields)
	}
}
func clone(value map[string]any) map[string]any {
	out := map[string]any{}
	if value == nil {
		return out
	}
	data, _ := json.Marshal(value)
	_ = json.Unmarshal(data, &out)
	return out
}
func checkConfig(config map[string]any, fields map[string]*credentialField) error {
	for key, value := range config {
		field := fields[key]
		if field == nil {
			continue
		}
		if field.secret {
			return auth.Invalid("Secret fields must be supplied through secrets")
		}
		nested, _ := value.(map[string]any)
		if err := checkConfig(nested, field.children); err != nil {
			return err
		}
	}
	return nil
}
func patchSecrets(previous, updates map[string]any, fields map[string]*credentialField) error {
	for key, value := range updates {
		if err := patchSecret(previous, key, value, fields[key]); err != nil {
			return err
		}
	}
	return nil
}
func patchSecret(previous map[string]any, key string, value any, field *credentialField) error {
	if field == nil {
		return auth.Invalid("Unknown secret field")
	}
	if field.secret {
		if value == nil {
			delete(previous, key)
			return nil
		}
		text, ok := value.(string)
		if !ok || text == "" {
			return auth.Invalid("Secret must be a nonempty string or null")
		}
		previous[key] = text
		return nil
	}
	nested, ok := value.(map[string]any)
	if !ok || len(field.children) == 0 {
		return auth.Invalid("Non-secret fields must be supplied through config")
	}
	old, _ := previous[key].(map[string]any)
	if old == nil {
		old = map[string]any{}
	}
	if err := patchSecrets(old, nested, field.children); err != nil {
		return err
	}
	previous[key] = old
	return nil
}
func mergeObject(out, source map[string]any) {
	for key, value := range source {
		nested, ok := value.(map[string]any)
		if !ok {
			out[key] = value
			continue
		}
		target, _ := out[key].(map[string]any)
		if target == nil {
			target = map[string]any{}
		}
		mergeObject(target, nested)
		out[key] = target
	}
}
func split(value map[string]any, fields map[string]*credentialField) (map[string]any, map[string]any) {
	public, secrets := map[string]any{}, map[string]any{}
	for key, item := range value {
		field := fields[key]
		if field != nil && field.secret {
			secrets[key] = item
			continue
		}
		nested, ok := item.(map[string]any)
		if field == nil || !ok {
			public[key] = item
			continue
		}
		a, b := split(nested, field.children)
		public[key] = a
		if len(b) > 0 {
			secrets[key] = b
		}
	}
	return public, secrets
}

// Explicit null is a removal instruction, including when the schema has defaults.
func clearDefaults(value, updates map[string]any) {
	for key, patch := range updates {
		if patch == nil {
			delete(value, key)
			continue
		}
		nested, ok := patch.(map[string]any)
		if !ok {
			continue
		}
		target, _ := value[key].(map[string]any)
		clearDefaults(target, nested)
	}
}

// Validate both supplied references and the final set, including retained values
// and schema defaults. Never resolve environment values during a metadata write.
func (s *Service) prepare(spec pkgspec.Schema, config, updates, previous map[string]any) (map[string]any, map[string]any, error) {
	if err := s.envPolicy.Validate(updates); err != nil {
		return nil, nil, referenceError(err)
	}
	public, sealed, err := prepare(spec, config, updates, previous)
	if err != nil {
		return nil, nil, err
	}
	if err := s.envPolicy.Validate(sealed); err != nil {
		return nil, nil, referenceError(err)
	}
	return public, sealed, nil
}
func referenceError(err error) error {
	if errors.Is(err, secret.ErrReferenceDenied) {
		return metastore.Error(400, "SF_SECRET_REF_DENIED", "Credential references must use the configured device-secret prefix; platform secrets are forbidden")
	}
	return metastore.Error(409, "SF_SECRET_UNRESOLVED", "Device credential environment reference is unavailable")
}
