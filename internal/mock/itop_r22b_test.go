package mock_test

import (
	"context"
	"testing"

	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/mockaudit"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestR22bITopMockAudit(t *testing.T) {
	p, report := pkgspec.Load("../../packages/itsm/itop-itsm-v3")
	require.Empty(t, report.Errors, report.String())
	result := mockaudit.AuditPackage(context.Background(), catalog.Entry{ID: p.Metadata.Name, Version: p.Metadata.Version}, p)
	require.True(t, result.Registered)
	require.Len(t, result.Checks, 8)
	for _, check := range result.Checks {
		t.Run(check.Kind+"/"+check.ID, func(t *testing.T) {
			if check.ID == "ticket.create" || check.ID == "ticket.comment" || check.ID == "ticket.close" {
				require.Equal(t, "rollback_unavailable", check.Reason, "%+v", check)
				require.Len(t, check.Phases, 4)
				for _, phase := range check.Phases[:3] {
					require.Equal(t, "ok", phase.Status, "%+v", check)
				}
				return
			}
			require.Equal(t, "ok", check.Status, "%+v", check)
			require.Zero(t, check.MappingErrors)
		})
	}
}
