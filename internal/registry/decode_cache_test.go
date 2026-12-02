package registry_test

import (
	"encoding/json"
	"testing"

	"github.com/JimWen/secfabric/internal/registry"
	"github.com/stretchr/testify/require"
)

func TestDecodeReusesVerifiedPackageButReverifiesChangedBytes(t *testing.T) {
	row := legacyStateRecord(t)
	first, err := registry.Decode(row)
	require.NoError(t, err)
	second, err := registry.Decode(row)
	require.NoError(t, err)
	require.Same(t, first, second, "identical stored bytes reuse the verified package")

	// A cached digest must not excuse different bytes: the tampered row misses
	// the cache and fails full verification.
	var files map[string][]byte
	require.NoError(t, json.Unmarshal([]byte(row.Spec), &files))
	files["README.md"] = append(files["README.md"], []byte("\nfake-tampered")...)
	changed, err := json.Marshal(files)
	require.NoError(t, err)
	tampered := row
	tampered.Spec = string(changed)
	_, err = registry.Decode(tampered)
	require.Error(t, err)

	// The storage format is part of the identity, so a legacy-only relaxation
	// is never reused for a format-1 record with the same bytes.
	strict := row
	strict.StorageVersion = 1
	_, err = registry.Decode(strict)
	require.Error(t, err)
}
