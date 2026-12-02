package registry_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestCustomDefinitionsImportConflictIncludesDisabledVersions(t *testing.T) {
	f := testutil.Setup(t)
	s := registry.New(f.DB, f.Auth, true)
	first, err := s.Import(f.Context, testutil.CustomPackage(t, "1.0.0", "string"))
	require.NoError(t, err)
	second, err := s.Import(f.Context, testutil.CustomPackage(t, "2.0.0", "string"))
	require.NoError(t, err)
	_, err = s.SetStatus(f.Context, first.Package.ID, "disabled")
	require.NoError(t, err)
	_, err = s.SetStatus(f.Context, second.Package.ID, "disabled")
	require.NoError(t, err)
	_, err = s.Import(f.Context, testutil.CustomPackage(t, "3.0.0", "integer"))
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, 409, safe.Status)
	require.Equal(t, "SF_CAPABILITY_CONFLICT", safe.Code)
	var count int64
	require.NoError(t, f.DB.Model(&model.PackageRecord{}).Count(&count).Error)
	require.EqualValues(t, 2, count)
}

func TestCustomDefinitionsConcurrentImports(t *testing.T) {
	concurrentDefinitions(t, testutil.Setup(t))
}
func TestPostgresCustomDefinitionsConcurrentImports(t *testing.T) {
	concurrentDefinitions(t, testutil.Postgres(t))
}
func concurrentDefinitions(t *testing.T, f testutil.Metadata) {
	paths := []string{testutil.CustomPackage(t, "1.0.0", "string"), testutil.CustomPackage(t, "2.0.0", "integer")}
	ready := make(chan struct{})
	failures := make(chan error, 2)
	for _, path := range paths {
		service := registry.New(f.DB, f.Auth, true)
		go func(path string) { <-ready; _, err := service.Import(f.Context, path); failures <- err }(path)
	}
	close(ready)
	good, conflicts := 0, 0
	for range 2 {
		err := <-failures
		if err == nil {
			good++
			continue
		}
		var safe *auth.Error
		require.ErrorAs(t, err, &safe)
		require.Equal(t, "SF_CAPABILITY_CONFLICT", safe.Code)
		conflicts++
	}
	require.Equal(t, 1, good)
	require.Equal(t, 1, conflicts)
	var count int64
	require.NoError(t, f.DB.Model(&model.PackageRecord{}).Count(&count).Error)
	require.EqualValues(t, 1, count)
}

func TestCustomDefinitionsComparePropertyNamedLikeAnnotation(t *testing.T) {
	f := testutil.Setup(t)
	s := registry.New(f.DB, f.Auth, true)
	for i, kind := range []string{"string", "integer"} {
		path := testutil.CustomPackage(t, []string{"1.0.0", "2.0.0"}[i], kind)
		file := filepath.Join(path, "capabilities.yaml")
		raw, err := os.ReadFile(file)
		require.NoError(t, err)
		raw = bytes.Replace(raw, []byte("filter: {type:"), []byte("x-sf-order: {type:"), 1)
		require.NoError(t, os.WriteFile(file, raw, 0600))
		_, err = s.Import(f.Context, path)
		if i == 0 {
			require.NoError(t, err)
			continue
		}
		var safe *auth.Error
		require.ErrorAs(t, err, &safe)
		require.Equal(t, "SF_CAPABILITY_CONFLICT", safe.Code)
	}
}

func TestLegacyPackageTestReportsRecoverManualCounts(t *testing.T) {
	f := testutil.Setup(t)
	s := registry.New(f.DB, f.Auth, true)
	imported, err := s.Import(f.Context, testutil.PackagePath(t))
	require.NoError(t, err)
	legacy := `{"success":true,"cases":[{"name":"manual pass","status":"PASS"},{"name":"manual skipped","status":"SKIPPED"}]}`
	require.NoError(t, f.DB.Model(&model.PackageRecord{}).Where("id = ?", imported.Package.ID).Update("test_report", legacy).Error)
	detail, err := s.Get(f.Context, imported.Package.ID)
	require.NoError(t, err)
	require.Equal(t, 2, detail.Tests.Manual)
	require.Zero(t, detail.Tests.Generated)
}

func TestCustomMutationDefinitionListingUsesEffectiveBindingRisk(t *testing.T) {
	f := testutil.Setup(t)
	s := registry.New(f.DB, f.Auth, true)
	ids := []int64{}
	for i, version := range []string{"1.0.0", "2.0.0"} {
		path := testutil.CustomPackage(t, version, "string")
		file := filepath.Join(path, "capabilities.yaml")
		raw, err := os.ReadFile(file)
		require.NoError(t, err)
		raw = bytes.Replace(raw, []byte("kind: readonly"), []byte("kind: mutation"), 1)
		raw = bytes.Replace(raw, []byte("risk: L0"), []byte("risk: L1"), 1)
		raw = bytes.Replace(raw, []byte("filter: {type: string}"), []byte("filter: {type: string, x-sf-target: opaque}"), 1)
		if i == 1 {
			raw = bytes.Replace(raw, []byte("definitions:\n"), []byte("    verify: {operation: blocklist.list, assert: 'true'}\n    rollback: [{id: undo, operation: blocklist.list}]\ndefinitions:\n"), 1)
			raw = bytes.Replace(raw, []byte("en: Read logs"), []byte("en: Alternate display title"), 1)
		}
		require.NoError(t, os.WriteFile(file, raw, 0600))
		imported, err := s.Import(f.Context, path)
		require.NoError(t, err)
		ids = append(ids, imported.Package.ID)
	}
	definition, found, err := registry.LookupCapability(f.DB, "x-secfabric.logs.read")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "L2", definition.Risk)
	_, err = s.SetStatus(f.Context, ids[0], "disabled")
	require.NoError(t, err)
	definition, found, err = registry.LookupCapability(f.DB, "x-secfabric.logs.read")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "L1", definition.Risk)
}

func TestImportRejectsMutationWithoutTargetWithLocation(t *testing.T) {
	f := testutil.Setup(t)
	path := testutil.CustomPackage(t, "1.0.0", "string")
	file := filepath.Join(path, "capabilities.yaml")
	raw, err := os.ReadFile(file)
	require.NoError(t, err)
	raw = bytes.Replace(raw, []byte("kind: readonly"), []byte("kind: mutation"), 1)
	raw = bytes.Replace(raw, []byte("risk: L0"), []byte("risk: L1"), 1)
	require.NoError(t, os.WriteFile(file, raw, 0600))
	_, err = registry.New(f.DB, f.Auth, true).Import(f.Context, path)
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_CAPABILITY_TARGET_REQUIRED", safe.Code)
	require.Equal(t, "capabilities.yaml", safe.Details["file"])
	require.Equal(t, "definitions[0].input", safe.Details["path"])
}
