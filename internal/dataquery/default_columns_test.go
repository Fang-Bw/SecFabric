package dataquery

import (
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/stretchr/testify/require"
)

func TestExportSubtypeDefaultColumns(t *testing.T) {
	k, ok := datakind.Lookup("event")
	require.True(t, ok)
	audit := []string{"event_time", "operator", "operator_ip", "action", "object", "result", "source_device"}
	general := []string{"event_time", "host_ip", "host_name", "pname", "ppname", "cmdline", "euser", "source_device"}
	for _, tc := range []struct {
		name                    string
		subtypes, columns, want []string
	}{
		{"audit", []string{"audit"}, nil, audit},
		{"audit repeated", []string{"audit", "audit"}, nil, audit},
		{"process fallback", []string{"process_start"}, nil, general},
		{"all fallback", nil, nil, general},
		{"mixed fallback", []string{"audit", "process_start"}, nil, general},
		{"explicit selection", []string{"audit"}, []string{"result", "operator"}, []string{"result", "operator"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			row := map[string]any{"event_time": "2026-10-07T00:00:00Z", "operator": "fake-admin", "operator_ip": "192.0.2.10", "action": "login", "object": "console", "result": "success", "source_device": "demo", "pname": "unused"}
			s := session{Kind: k, Request: Request{Kind: "event", DataTypes: tc.subtypes}, Rows: []map[string]any{row}}
			exported, err := exportRows(&s, "csv", tc.columns, 10)
			require.NoError(t, err)
			records, err := csv.NewReader(strings.NewReader(string(exported.Body))).ReadAll()
			require.NoError(t, err)
			require.Equal(t, tc.want, records[0])
			exported, err = exportRows(&s, "json", tc.columns, 10)
			require.NoError(t, err)
			var body struct {
				Rows []map[string]any `json:"rows"`
			}
			require.NoError(t, json.Unmarshal(exported.Body, &body))
			require.Len(t, body.Rows, 1)
			require.Len(t, body.Rows[0], len(tc.want))
			for _, key := range tc.want {
				require.Equal(t, row[key], body.Rows[0][key])
			}
		})
	}
}
