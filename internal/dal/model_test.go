package dal_test

import (
	"testing"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/dal/query"
	"github.com/stretchr/testify/require"
)

func TestGeneratedModelsRoundTripSchemaDefaults(t *testing.T) {
	db := openDB(t, true)
	user := model.User{Username: "generated-fixture", PasswordHash: "fake-hash"}
	require.NoError(t, db.Create(&user).Error)
	require.IsType(t, int64(0), user.ID, "IDs must represent PostgreSQL BIGINT values without truncation")
	got, err := query.Use(db).User.WithContext(t.Context()).Where(query.Use(db).User.Username.Eq("generated-fixture")).First()
	require.NoError(t, err)
	require.Equal(t, "active", got.Status)
	require.Zero(t, got.FailedAttempts)
	require.False(t, got.MustChangePassword)
	require.False(t, got.CreatedAt.IsZero())
	role := model.Role{Name: "fixture-role"}
	require.NoError(t, db.Create(&role).Error)
	require.Equal(t, "[]", role.Permissions)
}
