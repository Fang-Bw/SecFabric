package change

import (
	"testing"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/capability"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestProtectedDomainBlocksParentDomain(t *testing.T) {
	row := model.ProtectedTarget{Kind: "domain", Value: "api.corp.example", Reason: "core API"}
	require.True(t, protectedMatch(row, []capability.Target{{Kind: "domain", Value: "api.corp.example"}}))
	require.True(t, protectedMatch(row, []capability.Target{{Kind: "domain", Value: "API.CORP.EXAMPLE."}}))
	require.True(t, protectedMatch(row, []capability.Target{{Kind: "domain", Value: "v2.api.corp.example"}}))
	require.True(t, protectedMatch(row, []capability.Target{{Kind: "domain", Value: "corp.example"}}))
	require.True(t, protectedMatch(row, []capability.Target{{Kind: "domain", Value: "CORP.EXAMPLE."}}))
	require.True(t, protectedMatch(row, []capability.Target{{Kind: "domain", Value: "*.corp.example"}}))
	require.False(t, protectedMatch(row, []capability.Target{{Kind: "domain", Value: "evilcorp.example"}}))
	require.False(t, protectedMatch(row, []capability.Target{{Kind: "domain", Value: "other.example"}}))
}

func TestScopedReadReturnsNotFoundInsteadOfErrorWhenExcludedDeviceDeleted(t *testing.T) {
	f := testutil.Setup(t)
	s := New(f.DB, f.Auth, nil, nil, Options{})
	require.NoError(t, f.DB.Create(&model.PackageRecord{Name: "p", Version: "1.0.0", Digest: "fake-digest", ImportedBy: 1}).Error)
	dev1 := model.Device{ID: 101, Name: "d1", PackageName: "p", PackageVersion: "1.0.0", Labels: `{"zone":"a"}`, SecretCipher: []byte{}, SecretKeyID: "k", CreatedBy: 1}
	require.NoError(t, f.DB.Create(&dev1).Error)
	// Plan contains active device 101 plus an excluded device 999 that has since been deleted.
	plan := metastore.JSON([]PlanTarget{
		{DeviceID: 101, DeviceName: "d1"},
		{DeviceID: 999, DeviceName: "deleted-excluded", Excluded: "unsupported"},
	})
	row := model.Change{
		ID: 50, Capability: "network.block_ip", Input: `{"ip":"192.0.2.1"}`, Selector: `{}`,
		Reason: "test", Risk: "L1", Status: "succeeded", RequesterKind: "session", RequesterID: 1,
		RequesterUserID: 1, RequesterName: "admin", IdempotencyKey: "k-50", Plan: plan, Timeline: `[]`,
	}
	require.NoError(t, f.DB.Create(&row).Error)
	require.NoError(t, f.DB.Create(&model.ChangeTarget{ChangeID: 50, DeviceID: 101, DeviceName: "d1", PackageName: "p", PackageVersion: "1.0.0", Status: "succeeded", CapInput: `{}`, ApplySteps: `{}`, RollbackResults: `{}`, Steps: `[]`, RollbackSteps: `[]`}).Error)

	scopedPrincipal := &rbac.Principal{
		Kind:        rbac.KindSession,
		UserID:      2,
		Permissions: rbac.NewPermissionSet(rbac.ChangeRead),
		Scope:       rbac.UnionScopes(&rbac.Selector{Labels: map[string][]string{"zone": {"a"}}}),
	}
	_, err := s.scoped(f.DB, scopedPrincipal, 50)
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, 404, safe.Status)
}
