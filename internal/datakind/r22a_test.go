package datakind

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestR22aIncidentStateContract(t *testing.T) {
	k, ok := Lookup("incident")
	require.True(t, ok)
	require.False(t, k.Reserved)
	require.Equal(t, "state", k.TimeSemantics)
	for _, subtype := range []string{"incident", "service_request", "change", "problem", "task"} {
		require.True(t, k.HasSubtype(subtype), subtype)
	}
	require.Len(t, k.DataTypes, 5)
	fields := k.FieldMap()
	for _, field := range []string{"ticket_id", "ticket_number", "title", "status", "status_raw", "priority", "priority_raw", "assignee", "assignment_group", "requester", "category", "related_assets", "created_time", "updated_time", "resolved_time", "url", "external_ref"} {
		require.Contains(t, fields, field)
	}
	for field, values := range map[string][]string{"status": {"new", "assigned", "in_progress", "pending", "resolved", "closed", "canceled"}, "priority": {"p1", "p2", "p3", "p4"}} {
		actual := []string{}
		for _, e := range fields[field].Enum {
			actual = append(actual, e.Value.(string))
		}
		require.Equal(t, values, actual)
	}
	require.Contains(t, k.Columns(), "ticket_number")
	require.Contains(t, k.Columns(), "updated_time")
}
