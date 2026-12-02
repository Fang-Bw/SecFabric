package registry_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"testing"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

// This fixture predates D32: a state dataset maps the vendor timestamp. Loading
// it as a NEW package must fail; restoring verified stored bytes must succeed.
func legacyStateRecord(t *testing.T) model.PackageRecord {
	t.Helper()
	p, r := pkgspec.Load(testutil.PackagePath(t))
	require.Empty(t, r.Errors)
	p.Files["datasets.yaml"] = []byte(`datasets:
- id: legacy-hosts
  kind: asset
  data_types: [host]
  operation: blocklist.list
  time: {field: event_time, pushdown: {from: "${q.time.from}"}}
  map: {event_time: "timestamp(r.ts)", data_type: "'host'"}
`)
	delete(p.Files, "tests/cases/datasets.yaml")
	delete(p.Files, "interfaces.yaml")
	p.Files["tests/cases/legacy.yaml"] = []byte(`cases: [{name: legacy hosts, dataset: legacy-hosts, mock: [], expect: {success: true, rows: []}}]`)
	return recordWithFiles(t, p.Files)
}

// The historical algorithm hashes sorted filename, NUL, and the exact bytes.
// Calculate it independently of the parser to detect normalization on restore.
func recordWithFiles(t *testing.T, files map[string][]byte) model.PackageRecord {
	t.Helper()
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	hash := sha256.New()
	for _, name := range names {
		hash.Write([]byte(name))
		hash.Write([]byte{0})
		hash.Write(files[name])
	}
	raw, err := json.Marshal(files)
	require.NoError(t, err)
	return model.PackageRecord{Spec: string(raw), Digest: hex.EncodeToString(hash.Sum(nil))}
}

func TestLegacyStoredStatePackagePreservesBytesAndSemantics(t *testing.T) {
	row := legacyStateRecord(t)
	var original map[string][]byte
	require.NoError(t, json.Unmarshal([]byte(row.Spec), &original))
	strict, report := pkgspec.FromFiles(original)
	require.Equal(t, row.Digest, strict.Digest, "regression is validation, not digest drift")
	require.Contains(t, report.String(), "state datasets require")
	restored, err := registry.Decode(row)
	require.NoError(t, err)
	require.Equal(t, row.Digest, restored.Digest)
	require.Equal(t, original, restored.Files)
	require.Equal(t, "timestamp(r.ts)", restored.Datasets[0].Map["event_time"])
	require.Equal(t, map[string]any{"from": "${q.time.from}"}, restored.Datasets[0].Time.Pushdown)
}

func TestStoredPackageTamperingStillFails(t *testing.T) {
	row := legacyStateRecord(t)
	var files map[string][]byte
	require.NoError(t, json.Unmarshal([]byte(row.Spec), &files))
	files["README.md"] = []byte("fake-tampered-data-must-not-leak")
	changed, err := json.Marshal(files)
	require.NoError(t, err)
	row.Spec = string(changed)
	_, err = registry.Decode(row)
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_PACKAGE_CORRUPT", safe.Code)
	require.NotContains(t, err.Error(), "fake-tampered-data")
	// Legacy compatibility cannot excuse unsafe paths or expressions, even when
	// their bytes have the historically correct checksum.
	files["../escape"] = []byte("fake-payload")
	_, err = registry.Decode(recordWithFiles(t, files))
	require.Error(t, err)
}

func TestNewImportsRecordStorageVersion(t *testing.T) {
	f := testutil.Setup(t)
	service := registry.New(f.DB, f.Auth, false)
	installed, err := service.Import(f.Context, testutil.PackagePath(t))
	require.NoError(t, err)
	var version int64
	require.NoError(t, f.DB.Raw("SELECT storage_version FROM sf_package WHERE id = ?", installed.Package.ID).Scan(&version).Error)
	require.EqualValues(t, 1, version)
}

func TestStoredPackageProfilesFailClosed(t *testing.T) {
	legacy := legacyStateRecord(t)
	for _, version := range []int64{1, 2, -1} {
		row := legacy
		row.StorageVersion = version
		_, err := registry.Decode(row)
		require.Error(t, err, "format %d cannot authorize legacy validation", version)
	}
	var files map[string][]byte
	require.NoError(t, json.Unmarshal([]byte(legacy.Spec), &files))
	files["datasets.yaml"] = []byte(`datasets: [{id: legacy-hosts, kind: asset, data_types: [host], operation: blocklist.list, time: {field: event_time}, map: {event_time: "timestamp(r.ts)", data_type: "'host'", host_name: "secret.password"}}]`)
	_, err := registry.Decode(recordWithFiles(t, files))
	require.Error(t, err, "legacy mode still forbids secret outputs")
	files["datasets.yaml"] = []byte(`datasets: [{id: legacy-hosts, kind: asset, data_types: [host], operation: missing, time: {field: event_time}, map: {event_time: "timestamp(r.ts)", data_type: "'host'"}}]`)
	_, err = registry.Decode(recordWithFiles(t, files))
	require.Error(t, err, "legacy mode still validates references")
	for _, spec := range []string{"invalid-json", "null", "{}"} {
		row := legacy
		row.Spec = spec
		_, err = registry.Decode(row)
		var safe *auth.Error
		require.ErrorAs(t, err, &safe)
		require.Equal(t, "SF_PACKAGE_CORRUPT", safe.Code)
	}
}

func TestStoredPackageAppendedUnknownFileIsTampering(t *testing.T) {
	row := legacyStateRecord(t)
	var files map[string][]byte
	require.NoError(t, json.Unmarshal([]byte(row.Spec), &files))
	files["extra.txt"] = []byte("fake-unexpected-stored-file")
	raw, err := json.Marshal(files)
	require.NoError(t, err)
	row.Spec = string(raw)
	_, err = registry.Decode(row)
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_PACKAGE_CORRUPT", safe.Code)
}
