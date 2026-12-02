package datasources

import (
	"crypto/md5"
	"fmt"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestIntelIsAnIOCInventory(t *testing.T) {
	from := time.Date(2026, 10, 6, 9, 0, 0, 0, time.UTC)
	opts := Options{Name: "intel", Seed: 42}
	for _, subtype := range []string{"ip", "domain", "hash", "url"} {
		t.Run(subtype, func(t *testing.T) {
			rows := Generate(opts, "intel-"+subtype, from, from.Add(24*time.Hour))
			require.Equal(t, rows, Generate(opts, "intel-"+subtype, from, from.Add(24*time.Hour)))
			require.Len(t, rows, 40)
			seen, reputations := map[any]bool{}, map[any]bool{}
			for _, row := range rows {
				require.False(t, seen[row["ioc_value"]], "duplicate IOC: %v", row)
				seen[row["ioc_value"]], reputations[row["reputation"]] = true, true
				require.NotContains(t, row, "host_ip")
				require.NotContains(t, row, "host_name")
				first, err := time.Parse(time.RFC3339Nano, fmt.Sprint(row["first_seen"]))
				require.NoError(t, err)
				last, err := time.Parse(time.RFC3339Nano, fmt.Sprint(row["last_seen"]))
				require.NoError(t, err)
				require.True(t, first.Before(last) && !last.Before(from) && last.Before(from.Add(24*time.Hour)))
				require.Equal(t, map[string]float64{"malicious": 3, "suspicious": 2, "benign": 0}[row["reputation"].(string)], row["severity"])
				require.NotEmpty(t, row["tags"])
			}
			require.Len(t, reputations, 3)
		})
	}
	rows := Generate(opts, "intel-ip", from, from.Add(time.Hour))
	for _, row := range rows {
		if row["ioc_value"] == "203.0.113.66" {
			require.Equal(t, "malicious", row["reputation"])
			require.GreaterOrEqual(t, row["confidence"], float64(95))
			require.Equal(t, from.Add(27*time.Minute).Format(time.RFC3339Nano), row["last_seen"], "retain the documented attack-story time")
		}
	}
	p, report := pkgspec.Load("../../../packages/demo/demo-intel")
	require.Empty(t, report.Errors)
	for _, d := range p.Datasets {
		require.Equal(t, "event_time", d.Time.Field)
		require.Equal(t, "now", d.Map["event_time"])
		require.NotEmpty(t, d.Map["last_seen"])
	}
	// Every IOC is updated hourly; arbitrary rolling-hour workloads still saturate the cap.
	opts.RowsPerHour = 5000
	require.Len(t, Generate(opts, "intel-ip", from.Add(13*time.Minute), from.Add(73*time.Minute)), 5000)
}

func TestDemoAlertAndHashSemantics(t *testing.T) {
	from := time.Date(2026, 10, 6, 9, 0, 0, 0, time.UTC)
	names, times := map[string]bool{}, map[string]bool{}
	for _, source := range []string{"hids", "edr", "ndr"} {
		rows := Generate(Options{Name: source, Seed: 42}, "alert", from, from.Add(time.Hour))
		require.Equal(t, rows, Generate(Options{Name: source, Seed: 42}, "alert", from, from.Add(time.Hour)))
		for _, row := range rows {
			require.NotContains(t, row["alert_name"], "Demo ")
			require.Regexp(t, `[\p{Han}].* / [A-Za-z]`, row["alert_name"])
			require.NotEmpty(t, row["description"])
			if row["data_type"] == "c2" || row["data_type"] == "data_exfiltration" {
				require.Equal(t, row["host_ip"], row["src_ip"])
				require.Equal(t, "203.0.113.66", row["dst_ip"])
			}
		}
		names[rows[0]["alert_name"].(string)], times[rows[0]["event_time"].(string)] = true, true
	}
	require.Len(t, names, 3, "source-specific naming")
	require.Len(t, times, 3, "distinct detection times")
	for _, dataset := range []string{"event-process_start", "event-file"} {
		for _, row := range Generate(Options{Name: "hids", Seed: 42}, dataset, from, from.Add(time.Hour)) {
			require.Equal(t, fmt.Sprintf("%x", md5.Sum([]byte(row["file_path"].(string)))), row["file_md5"])
		}
	}
}

func TestSourceDelayDoesNotLoseHourBoundaryRows(t *testing.T) {
	from := time.Date(2026, 10, 6, 1, 0, 0, 0, time.UTC)
	rows := Generate(Options{Name: "ndr", Seed: 42, RowsPerHour: 5000}, "event-network_connection", from, from.Add(time.Hour))
	require.Len(t, rows, 5000)
}
