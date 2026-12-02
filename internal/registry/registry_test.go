package registry_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/audit"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestPackageImportImmutableStorageAndLifecycle(t *testing.T) {
	f := testutil.Setup(t)
	s := registry.New(f.DB, f.Auth, true)
	result, err := s.Import(f.Context, testutil.PackagePath(t))
	require.NoError(t, err)
	require.True(t, result.Tests.Success)
	require.Equal(t, "active", result.Package.Status)
	again, err := s.Import(f.Context, testutil.PackagePath(t))
	require.NoError(t, err)
	require.Equal(t, result.Package.ID, again.Package.ID)
	require.True(t, again.Existing)
	different := testutil.PackageCopy(t, func(files map[string][]byte) { files["README.md"] = []byte("Different content") })
	_, err = s.Import(f.Context, different)
	require.Error(t, err)
	require.Contains(t, err.Error(), "different content")
	detail, err := s.Get(f.Context, result.Package.ID)
	require.NoError(t, err)
	require.Equal(t, "session", detail.AuthType)
	require.GreaterOrEqual(t, len(detail.Operations), 15)
	require.GreaterOrEqual(t, len(detail.Bindings), 8)
	require.NotEmpty(t, detail.Readme)
	serialized, err := json.Marshal(detail)
	require.NoError(t, err)
	require.NotContains(t, string(serialized), "fake-demo-password")
	require.NotContains(t, string(serialized), "fake-session")
	page, err := s.List(f.Context, registry.Filter{Keyword: "demo", Vendor: "secfabric", DeviceType: "firewall"})
	require.NoError(t, err)
	require.EqualValues(t, 1, page.Total)
	_, err = s.SetStatus(f.Context, detail.ID, "disabled")
	require.NoError(t, err)
	_, _, err = s.Active(f.Context, "demo-firewall", testutil.PackageVersion(t))
	require.Error(t, err)
	_, err = s.SetStatus(f.Context, detail.ID, "active")
	require.NoError(t, err)
	_, p, err := s.Active(f.Context, "demo-firewall", testutil.PackageVersion(t))
	require.NoError(t, err)
	require.Equal(t, result.Package.Digest, p.Digest)
	require.NoError(t, f.DB.Exec("INSERT INTO sf_device(name,package_name,package_version,secret_cipher,secret_key_id) VALUES ('reference','demo-firewall',?,?,'fake-key')", testutil.PackageVersion(t), []byte("fake-encrypted")).Error)
	require.Error(t, s.Delete(f.Context, detail.ID))
	require.NoError(t, f.DB.Exec("DELETE FROM sf_device").Error)
	require.NoError(t, s.Delete(f.Context, detail.ID))
	_, err = s.Get(f.Context, detail.ID)
	require.Error(t, err)
	chain, err := audit.New(f.DB).Verify(f.Context)
	require.NoError(t, err)
	require.True(t, chain.OK)
}
func TestPackageValidationOfflineFailureAndTraversalRejected(t *testing.T) {
	f := testutil.Setup(t)
	s := registry.New(f.DB, f.Auth, true)
	invalid := testutil.PackageCopy(t, func(files map[string][]byte) { files["connector.yaml"] = []byte("transport: forbidden") })
	result, err := s.Import(f.Context, invalid)
	require.Error(t, err)
	require.NotEmpty(t, result.Validation.Errors)
	failing := testutil.PackageCopy(t, func(files map[string][]byte) {
		files["tests/cases/firewall.yaml"] = bytes.ReplaceAll(files["tests/cases/firewall.yaml"], []byte("output.version == '1.0.0-demo'"), []byte("false"))
	})
	result, err = s.Import(f.Context, failing)
	require.Error(t, err)
	require.False(t, result.Tests.Success)
	require.NoError(t, f.DB.Exec("INSERT INTO sf_setting(key,value) VALUES ('packages.runTestsOnImport','false')").Error)
	result, err = s.Import(f.Context, failing)
	require.NoError(t, err)
	require.False(t, result.TestsRun)
	var buffer bytes.Buffer
	gz := gzip.NewWriter(&buffer)
	tw := tar.NewWriter(gz)
	require.NoError(t, tw.WriteHeader(&tar.Header{Name: "../escape", Mode: 0600, Size: 1}))
	_, err = tw.Write([]byte("x"))
	require.NoError(t, err)
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())
	path := filepath.Join(t.TempDir(), "bad.sfpkg")
	require.NoError(t, os.WriteFile(path, buffer.Bytes(), 0600))
	_, err = s.Import(f.Context, path)
	require.Error(t, err)
}

func TestRejectedImportIsAuditedWithoutPayload(t *testing.T) {
	f := testutil.Setup(t)
	s := registry.New(f.DB, f.Auth, true)
	path := testutil.PackageCopy(t, func(files map[string][]byte) { files["connector.yaml"] = []byte("transport: fake-private-payload") })
	_, err := s.Import(f.Context, path)
	require.Error(t, err)
	var events []model.AuditLog
	require.NoError(t, f.DB.Where("action = ?", "package.import").Find(&events).Error)
	require.Len(t, events, 1)
	require.Equal(t, "failure", events[0].Result)
	require.NotContains(t, events[0].Detail, "fake-private-payload")
	require.Contains(t, events[0].Detail, "SF_PACKAGE_INVALID")
}

func TestPackageMutationRollsBackIfAuditCannotBeWritten(t *testing.T) {
	f := testutil.Setup(t)
	s := registry.New(f.DB, f.Auth, true)
	require.NoError(t, f.DB.Exec("CREATE TRIGGER reject_r3_audit BEFORE INSERT ON sf_audit_log BEGIN SELECT RAISE(ABORT, 'fake audit unavailable'); END").Error)
	_, err := s.Import(f.Context, testutil.PackagePath(t))
	require.Error(t, err)
	var count int64
	require.NoError(t, f.DB.Model(&model.PackageRecord{}).Count(&count).Error)
	require.Zero(t, count)
}

func TestImportOptionalInterfacesAndUnclassifiedCount(t *testing.T) {
	for _, partial := range []bool{false, true} {
		t.Run(map[bool]string{false: "missing", true: "partial"}[partial], func(t *testing.T) {
			f := testutil.Setup(t)
			s := registry.New(f.DB, f.Auth, true)
			path := testutil.PackageCopy(t, func(files map[string][]byte) {
				delete(files, "interfaces.yaml")
				if partial {
					files["interfaces.yaml"] = []byte("interfaces: [{operation: system.info, class: raw, fieldSource: none, status: confirmed}]")
				}
			})
			p, _ := pkgspec.Load(path)
			count := len(pkgspec.Classify(p).Unclassified)
			require.Positive(t, count)
			imported, err := s.Import(f.Context, path)
			require.NoError(t, err)
			require.True(t, imported.TestsRun)
			require.True(t, imported.Tests.Success)
			detail, err := s.Get(f.Context, imported.Package.ID)
			require.NoError(t, err)
			require.Len(t, detail.Operations, len(p.Operations))
			again, err := s.Import(f.Context, path)
			require.NoError(t, err)
			require.True(t, again.Existing)
			for _, result := range []any{imported, detail, again} {
				raw, err := json.Marshal(result)
				require.NoError(t, err)
				var public map[string]any
				require.NoError(t, json.Unmarshal(raw, &public))
				require.Equal(t, float64(count), public["unclassifiedCount"])
			}
		})
	}
}
