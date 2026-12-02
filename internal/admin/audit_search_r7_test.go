package admin

import (
	"testing"

	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestAuditUsernameSearchPartialCaseInsensitiveAndLiteralWildcards(t *testing.T) {
	checkAuditUsernameSearch(t, setup(t))
}

func TestPostgresAuditUsernameSearchPartialCaseInsensitiveAndLiteralWildcards(t *testing.T) {
	metadata := testutil.Postgres(t)
	checkAuditUsernameSearch(t, &fixture{s: New(metadata.Auth), a: metadata.Auth, db: metadata.DB, ctx: metadata.Context})
}

func checkAuditUsernameSearch(t *testing.T, f *fixture) {
	t.Helper()
	f.create(t, "search-fixture")
	for _, keyword := range []string{"ADMIN", "dmi"} {
		page, err := f.s.Audit(f.ctx, AuditFilter{ActorName: keyword})
		require.NoError(t, err)
		require.Positive(t, page.Total, keyword)
		for _, event := range page.Items {
			require.Equal(t, "admin", event.ActorName)
		}
	}
	for _, keyword := range []string{"%", "_", "!", "' OR 1=1--"} {
		page, err := f.s.Audit(f.ctx, AuditFilter{ActorName: keyword})
		require.NoError(t, err)
		require.Zero(t, page.Total, keyword)
	}
	f.create(t, "ops_user")
	f.login(t, "ops_user", fakePassword)
	page, err := f.s.Audit(f.ctx, AuditFilter{ActorName: "_"})
	require.NoError(t, err)
	require.Positive(t, page.Total)
	for _, event := range page.Items {
		require.Equal(t, "ops_user", event.ActorName)
	}
}
