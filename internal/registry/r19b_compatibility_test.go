package registry_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/JimWen/secfabric/internal/testutil/packagehistory"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"
)

func TestR19bATrustInstalledVersionCanCoexistWithPatch(t *testing.T) {
	r19bATrustCoexistence(t, testutil.Setup(t))
}

func TestPostgresR19bATrustInstalledVersionCanCoexistWithPatch(t *testing.T) {
	r19bATrustCoexistence(t, testutil.Postgres(t))
}

func r19bATrustCoexistence(t *testing.T, f testutil.Metadata) {
	t.Helper()
	s := registry.New(f.DB, f.Auth, true)
	old := t.TempDir()
	for name, data := range packagehistory.Files(t, "identity/sangfor-atrust-v3") {
		path := filepath.Join(old, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0700))
		require.NoError(t, os.WriteFile(path, data, 0600))
	}
	first, err := s.Import(f.Context, old)
	require.NoError(t, err)
	_, err = s.SetStatus(f.Context, first.Package.ID, "disabled")
	require.NoError(t, err)
	current := filepath.Join(packagehistory.Root(t), "packages/identity/sangfor-atrust-v3")
	patch, err := s.Import(f.Context, current)
	require.NoError(t, err)
	require.NotEqual(t, first.Package.ID, patch.Package.ID)
	_, err = s.SetStatus(f.Context, first.Package.ID, "active")
	require.NoError(t, err)
	def, ok, err := registry.LookupCapability(f.DB, "x-sangfor.user_details.read")
	require.NoError(t, err)
	require.True(t, ok)
	require.Contains(t, def.Input["properties"], "directoryDomain")
	oldDetail, err := s.Get(f.Context, first.Package.ID)
	require.NoError(t, err)
	require.Equal(t, first.Package.Digest, oldDetail.Digest)
	oldPackage, report := pkgspec.Load(old)
	require.Empty(t, report.Errors, report.String())
	e := executor.New(executor.Options{})
	defer e.Close()
	_, err = runner.New(e).Execute(f.Context, executor.Device{ID: "old-package", PackageRef: oldPackage}, "x-sangfor.user_details.read", map[string]any{"id": "fake-user", "directoryDomain": "fake-directory"}, 0)
	require.Error(t, err, "global discovery must not overwrite the old device schema")
	require.Contains(t, err.Error(), "SF_INPUT_INVALID")
}

func optionalReadPackage(t *testing.T, version, name string, properties map[string]any, root map[string]any) string {
	t.Helper()
	path := testutil.CustomPackage(t, version, "string")
	raw, err := os.ReadFile(filepath.Join(path, "capabilities.yaml"))
	require.NoError(t, err)
	var body map[string]any
	require.NoError(t, yaml.Unmarshal(raw, &body))
	input := body["definitions"].([]any)[0].(map[string]any)["input"].(map[string]any)
	input["additionalProperties"] = false
	for k, v := range properties {
		input["properties"].(map[string]any)[k] = v
	}
	for k, v := range root {
		input[k] = v
	}
	raw, err = json.Marshal(body)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(path, "capabilities.yaml"), raw, 0600))
	if name != "" {
		raw, err = os.ReadFile(filepath.Join(path, "package.yaml"))
		require.NoError(t, err)
		var manifest map[string]any
		require.NoError(t, yaml.Unmarshal(raw, &manifest))
		manifest["metadata"].(map[string]any)["name"] = name
		raw, err = json.Marshal(manifest)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(path, "package.yaml"), raw, 0600))
	}
	_, check := pkgspec.Load(path)
	require.Empty(t, check.Errors, check.String())
	return path
}

func TestR19bReadonlyOptionalFieldsCoexistAndMergeInEitherOrder(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		t.Run(map[bool]string{false: "forward", true: "reverse"}[reverse], func(t *testing.T) {
			f := testutil.Setup(t)
			s := registry.New(f.DB, f.Auth, true)
			paths := []string{optionalReadPackage(t, "1.0.0", "", nil, nil), optionalReadPackage(t, "1.0.1", "", map[string]any{"directory": map[string]any{"type": "string"}}, nil), optionalReadPackage(t, "1.0.2", "", map[string]any{"region": map[string]any{"type": "string"}}, nil)}
			if reverse {
				paths[0], paths[2] = paths[2], paths[0]
			}
			for _, path := range paths {
				_, err := s.Import(f.Context, path)
				require.NoError(t, err)
			}
			def, ok, err := registry.LookupCapability(f.DB, "x-secfabric.logs.read")
			require.NoError(t, err)
			require.True(t, ok)
			require.Contains(t, def.Input["properties"], "directory")
			require.Contains(t, def.Input["properties"], "region")
			require.Contains(t, def.Input["properties"], "filter")
		})
	}
}

func TestR19bOptionalCompatibilityDoesNotRelaxOtherContracts(t *testing.T) {
	for _, tc := range []struct {
		name, owner string
		props, root map[string]any
	}{
		{"other package", "fake-other-package", map[string]any{"directory": map[string]any{"type": "string"}}, nil},
		{"changed field type", "", map[string]any{"filter": map[string]any{"type": "integer"}}, nil},
		{"new required", "", map[string]any{"directory": map[string]any{"type": "string"}}, map[string]any{"required": []any{"directory"}}},
		{"changed root constraint", "", nil, map[string]any{"maxProperties": 1}},
		{"new default changes old calls", "", map[string]any{"directory": map[string]any{"type": "string", "default": "local"}}, nil},
		{"non-display order payload", "", nil, map[string]any{"x-sf-order": map[string]any{"const": "changed"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := testutil.Setup(t)
			s := registry.New(f.DB, f.Auth, true)
			_, err := s.Import(f.Context, optionalReadPackage(t, "1.0.0", "", nil, nil))
			require.NoError(t, err)
			_, err = s.Import(f.Context, optionalReadPackage(t, "1.0.1", tc.owner, tc.props, tc.root))
			var safe *auth.Error
			require.ErrorAs(t, err, &safe)
			require.Equal(t, "SF_CAPABILITY_CONFLICT", safe.Code)
		})
	}
}

func TestR19bReadonlyAdditionCannotNarrowOpenInput(t *testing.T) {
	f := testutil.Setup(t)
	s := registry.New(f.DB, f.Auth, true)
	root := map[string]any{"additionalProperties": true}
	_, err := s.Import(f.Context, optionalReadPackage(t, "1.0.0", "", nil, root))
	require.NoError(t, err)
	_, err = s.Import(f.Context, optionalReadPackage(t, "1.0.1", "", map[string]any{"directory": map[string]any{"type": "string"}}, root))
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_CAPABILITY_CONFLICT", safe.Code)
}

func TestR19bReadonlyAdditionCannotChangeExistingReferenceTargets(t *testing.T) {
	f := testutil.Setup(t)
	s := registry.New(f.DB, f.Auth, true)
	// The old reference points to an unconstrained schema. Adding a property
	// named "not" would also change that target into a non-string schema.
	old := map[string]any{"filter": map[string]any{"$ref": "#/properties"}}
	patch := map[string]any{
		"filter": map[string]any{"$ref": "#/properties"},
		"not":    map[string]any{"type": "string"},
	}
	_, err := s.Import(f.Context, optionalReadPackage(t, "1.0.0", "", old, nil))
	require.NoError(t, err)
	_, err = s.Import(f.Context, optionalReadPackage(t, "1.0.1", "", patch, nil))
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_CAPABILITY_CONFLICT", safe.Code)
}
