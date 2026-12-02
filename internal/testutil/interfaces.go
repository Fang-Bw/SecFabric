package testutil

import (
	"encoding/json"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

// UnbindReadonlyInterfaces keeps fixtures coherent when they deliberately remove
// readonly capability bindings. Dataset and hidden classifications stay intact.
func UnbindReadonlyInterfaces(t *testing.T, files map[string][]byte) {
	t.Helper()
	var manifest struct {
		Interfaces []pkgspec.InterfaceClassification `json:"interfaces"`
	}
	require.NoError(t, json.Unmarshal(files["interfaces.yaml"], &manifest))
	for i := range manifest.Interfaces {
		entry := &manifest.Interfaces[i]
		if entry.Class == "capability" || entry.Class == "device-status" {
			entry.Class, entry.Target = "raw", ""
		}
	}
	data, err := json.Marshal(manifest)
	require.NoError(t, err)
	files["interfaces.yaml"] = data
}
