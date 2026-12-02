package mock_test

import (
	"context"
	"testing"

	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/mockaudit"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestR22bGLPIMockAudit(t *testing.T) {
	p, report := pkgspec.Load("../../packages/itsm/glpi-v11")
	require.Empty(t, report.Errors, report.String())
	result := mockaudit.AuditPackage(context.Background(), catalog.Entry{ID: "glpi-v11", Version: p.Metadata.Version}, p)
	require.True(t, result.Registered)
	for _, check := range result.Checks {
		if check.ID == "ticket.comment" || check.ID == "ticket.close" {
			require.Equal(t, "rollback_unavailable", check.Reason, "%+v", check)
			require.True(t, check.DeclaredIrreversible)
			require.Len(t, check.Phases, 4)
			for _, phase := range check.Phases[:3] {
				require.Equal(t, "ok", phase.Status, "%+v", check)
			}
			continue
		}
		require.Equal(t, "ok", check.Status, "%+v", check)
	}
}
