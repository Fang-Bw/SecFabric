package convert

import (
	"encoding/json"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestReportSeparatesProvenanceAuthenticationAndGapAttribution(t *testing.T) {
	var r Report
	require.NoError(t, json.Unmarshal([]byte(`{"pathSource":"static","authStatus":"mapped","entries":[{"source":"a","status":"unsupported","category":"body","gapType":"protocol-gap"},{"source":"b","status":"needs-manual","category":"path","gapType":"converter-gap"},{"source":"note","status":"needs-manual","category":"auth","gapType":"converter-gap","note":true}]}`), &r))
	r.Recount()
	encoded, err := json.Marshal(r)
	require.NoError(t, err)
	require.Contains(t, string(encoded), `"pathSource":"static"`)
	require.Contains(t, string(encoded), `"authStatus":"mapped"`)
	require.NotContains(t, string(encoded), `"tier"`)
	require.Equal(t, 2, r.Summary.SourceEntries)
	require.Equal(t, 1, r.Summary.Gaps["protocol-gap"])
	require.Equal(t, 2, r.Summary.Gaps["converter-gap"])
	require.Contains(t, r.Markdown(), "protocol-gap")
}
