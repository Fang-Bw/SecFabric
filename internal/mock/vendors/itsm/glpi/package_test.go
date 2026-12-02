package glpi

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

const packagePath = "../../../../../packages/itsm/glpi-v11"

func TestPackageOfflineContracts(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	result := pkgtest.Run(context.Background(), p, "")
	require.GreaterOrEqual(t, len(result.Cases), 10)
	for _, c := range result.Cases {
		require.Equal(t, "PASS", c.Status, c.Name+": "+c.Message)
	}
}

func TestDatasetNormalizesUnknownStatusWithoutLosingTicket(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	dataset, ok := p.Dataset("incident-tickets")
	require.True(t, ok)
	raw := ticket(1, "Future status", "Synthetic evidence", 3, "2026-10-19T00:00:00Z")
	raw["status"] = map[string]any{"id": 99, "name": "Future status"}
	row, err := dataset.Normalize(context.Background(), raw)
	require.NoError(t, err)
	require.Nil(t, row["status"])
	require.Equal(t, "99", row["status_raw"])
	require.Equal(t, "p3", row["priority"])
	require.Equal(t, "1", row["ticket_id"])
	assertRawJSON(t, raw, row["raw"])
}

func TestDatasetNormalizesUnknownPriorityWithoutLosingTicket(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	dataset, ok := p.Dataset("incident-tickets")
	require.True(t, ok)
	raw := ticket(1, "Future priority", "Synthetic evidence", 3, "2026-10-19T00:00:00Z")
	raw["priority"] = 6
	row, err := dataset.Normalize(context.Background(), raw)
	require.NoError(t, err)
	require.Nil(t, row["priority"])
	require.Equal(t, "6", row["priority_raw"])
	require.Equal(t, "new", row["status"])
	require.Equal(t, "1", row["ticket_id"])
	assertRawJSON(t, raw, row["raw"])
}

func assertRawJSON(t *testing.T, expected, actual any) {
	t.Helper()
	want, err := json.Marshal(expected)
	require.NoError(t, err)
	got, err := json.Marshal(actual)
	require.NoError(t, err)
	require.JSONEq(t, string(want), string(got))
}
