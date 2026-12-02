package change_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	examples "github.com/JimWen/secfabric/examples/packages"
	"github.com/JimWen/secfabric/internal/capability"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/oapi"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/testutil"
	js "github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/stretchr/testify/require"
)

func TestFailedMutationOutputIsNotPublished(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	files, err := examples.DemoFiles()
	require.NoError(t, err)
	files["package.yaml"] = bytes.ReplaceAll(files["package.yaml"], []byte("version: "+testutil.PackageVersion(t)), []byte("version: 1.0.99"))
	files["capabilities.yaml"] = bytes.Replace(files["capabilities.yaml"], []byte("output: { applied: true }"), []byte("output: { applied: invalid-type }"), 1)
	dir := t.TempDir()
	for name, data := range files {
		path := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0755))
		require.NoError(t, os.WriteFile(path, data, 0644))
	}
	_, err = registry.New(f.DB, f.Auth, false).Import(f.Context, dir)
	require.NoError(t, err)
	_, err = f.devices.Switch(f.Context, f.id, device.SwitchInput{PackageName: "demo-firewall", PackageVersion: "1.0.99"})
	require.NoError(t, err)
	created, err := f.s.Create(f.Context, f.request("192.0.2.153"))
	require.NoError(t, err)
	require.Equal(t, "failed", created.Status)
	require.Equal(t, "SF_OUTPUT_SCHEMA", created.Targets[0].ErrorCode)
	require.Nil(t, created.Targets[0].Output)
	reloaded, err := f.s.Get(f.Context, created.ID)
	require.NoError(t, err)
	require.Nil(t, reloaded.Targets[0].Output)
	require.False(t, f.exists(t, "192.0.2.153"))
	doc, err := oapi.Document(capability.List())
	require.NoError(t, err)
	obj := func(v any) map[string]any { return v.(map[string]any) }
	op := obj(obj(obj(doc["paths"])["/oapi/v1/changes"])["post"])
	response := obj(obj(obj(obj(op["responses"])["200"])["content"])["application/json"])["schema"]
	compiler := js.NewCompiler()
	require.NoError(t, compiler.AddResource("urn:sf:review-output", map[string]any{"components": doc["components"], "checked": response}))
	compiled, err := compiler.Compile("urn:sf:review-output#/checked")
	require.NoError(t, err)
	raw, err := json.Marshal(created)
	require.NoError(t, err)
	var value any
	require.NoError(t, json.Unmarshal(raw, &value))
	// The administration console includes rollback audit context and localized
	// capability titles. The OAPI
	// adapter projects Detail into the independent generated OAPIChangeDetail
	// contract, which intentionally omits those fields; match that wire projection.
	delete(value.(map[string]any), "rollbacks")
	delete(value.(map[string]any), "capabilityTitle")
	require.NoError(t, compiled.Validate(value))
}
