package datasources

import (
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestSecondaryHostSupportsCrossVendorInvestigation(t *testing.T) {
	from := time.Date(2026, 10, 7, 8, 0, 0, 0, time.UTC)
	for _, dataset := range []string{"asset-host", "alert", "baseline"} {
		rows := Generate(Options{Name: "hids", Seed: 42}, dataset, from, from.Add(time.Hour))
		matched := []map[string]any{}
		for _, row := range rows {
			if row["host_ip"] == "192.0.2.41" {
				matched = append(matched, row)
			}
		}
		require.NotEmpty(t, matched, dataset)
		for _, row := range matched {
			require.Equal(t, "lab-node-01", row["host_name"])
		}
	}
}
