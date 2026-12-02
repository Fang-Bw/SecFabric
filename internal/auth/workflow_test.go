package auth

import (
	"context"
	"testing"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestWorkflowUserRequiresPrivateContextAndReloadsBindings(t *testing.T) {
	f := setup(t)
	f.bootstrap(t)
	var user model.User
	require.NoError(t, f.db.First(&user).Error)
	require.NoError(t, f.db.Model(&user).Update("must_change_password", false).Error)
	ctx := WithWorkflowUser(context.Background(), user.ID)
	require.NoError(t, f.s.WithActor(ctx, rbac.DispatchExecute, false, func(_ *gorm.DB, p *rbac.Principal) error {
		require.Equal(t, rbac.KindUser, p.Kind)
		require.Equal(t, "admin", p.Username)
		require.True(t, p.Scope.All)
		return nil
	}))
	bare := rbac.WithPrincipal(context.Background(), &rbac.Principal{Kind: rbac.KindUser, UserID: user.ID})
	assertCode(t, f.s.WithActor(bare, "", false, func(*gorm.DB, *rbac.Principal) error { t.Fatal("untrusted workflow principal accepted"); return nil }), "SF_UNAUTHENTICATED")
	role := model.Role{Name: "workflow-limited", Permissions: `["dispatch:execute"]`}
	require.NoError(t, f.db.Create(&role).Error)
	require.NoError(t, f.db.Model(&model.RoleBinding{}).Where("user_id = ?", user.ID).Update("role_id", role.ID).Error)
	assertCode(t, f.s.WithActor(ctx, rbac.ChangeCreate, false, func(*gorm.DB, *rbac.Principal) error { t.Fatal("stale permissions accepted"); return nil }), "SF_FORBIDDEN")
	require.NoError(t, f.db.Model(&user).Update("status", "disabled").Error)
	assertCode(t, f.s.WithActor(ctx, rbac.DispatchExecute, false, func(*gorm.DB, *rbac.Principal) error { t.Fatal("disabled user accepted"); return nil }), "SF_UNAUTHENTICATED")
}
