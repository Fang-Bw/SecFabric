package device

import (
	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestCredentialReferencedSecretNeverBecomesPublic(t *testing.T) {
	spec := pkgspec.Schema{"type": "object", "$defs": map[string]any{"password": map[string]any{"type": "string", "x-sf-secret": true}}, "properties": map[string]any{"password": map[string]any{"$ref": "#/$defs/password"}}}
	_, _, err := prepare(spec, map[string]any{"password": "fake-referenced-secret"}, nil, nil)
	require.Error(t, err, "referenced secret must be rejected from public config")
	public, sealed, err := prepare(spec, nil, map[string]any{"password": "fake-referenced-secret"}, nil)
	require.NoError(t, err)
	require.Empty(t, public)
	require.Equal(t, "fake-referenced-secret", sealed["password"])
}

func TestCredentialSchemaErrorsHaveSafeFieldPaths(t *testing.T) {
	spec := pkgspec.Schema{"type": "object", "required": []any{"password"}, "properties": map[string]any{"password": map[string]any{"type": "string", "minLength": 20, "x-sf-secret": true}, "port": map[string]any{"type": "integer", "minimum": 1}}}
	_, _, err := prepare(spec, map[string]any{"port": 0}, map[string]any{"password": "fake-bad-secret"}, nil)
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, map[string]string{"password": "schema.invalid", "port": "schema.invalid"}, safe.Details["fields"])
	require.NotContains(t, err.Error(), "fake-bad-secret")
}

func TestCredentialReferenceSiblingCannotRemoveSecretAnnotation(t *testing.T) {
	spec := pkgspec.Schema{"type": "object", "$defs": map[string]any{"base": map[string]any{"properties": map[string]any{"password": map[string]any{"type": "string", "x-sf-secret": true}}}}, "$ref": "#/$defs/base", "properties": map[string]any{"password": map[string]any{"title": "Password"}}}
	_, _, err := prepare(spec, map[string]any{"password": "fake-private-password"}, nil, nil)
	require.Error(t, err)
	public, sealed, err := prepare(spec, nil, map[string]any{"password": "fake-private-password"}, nil)
	require.NoError(t, err)
	require.Empty(t, public)
	require.Equal(t, "fake-private-password", sealed["password"])
}

func TestCredentialExplicitClearOverridesDefault(t *testing.T) {
	spec := pkgspec.Schema{"type": "object", "properties": map[string]any{"password": map[string]any{"type": "string", "x-sf-secret": true, "default": "fake-default"}}}
	public, sealed, err := prepare(spec, nil, map[string]any{"password": nil}, map[string]any{"password": "fake-old"})
	require.NoError(t, err)
	require.Empty(t, public)
	require.Empty(t, sealed)
}
