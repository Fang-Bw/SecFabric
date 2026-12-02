package firewall

import (
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestRecordsDeterminismAndWindowSemantics(t *testing.T) {
	from := time.Date(2026, 10, 6, 9, 0, 0, 0, time.UTC)
	to := from.Add(time.Hour)
	for _, id := range []string{"config-route", "config-object", "config-log-forward", "metric-top-source", "metric-traffic", "event-audit"} {
		rows := Records(42, id, from, to)
		require.Equal(t, rows, Records(42, id, from, to))
		require.NotEqual(t, rows, Records(43, id, from, to))
		require.Len(t, rows, 6)
		require.Equal(t, rows[1:5], Records(42, id, from.Add(10*time.Minute), from.Add(50*time.Minute)))
		for _, row := range rows {
			if id == "metric-traffic" || id == "metric-top-source" {
				require.Equal(t, row["event_time"], row["window_end"])
			}
		}
	}
}
