package pkgspec

import (
	"encoding/json"
	"testing"

	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/stretchr/testify/require"
)

func TestStateDatasetTimeContract(t *testing.T) {
	p, report := FromFiles(datasetFixture(t))
	require.Empty(t, report.Errors)
	for _, kind := range []string{"asset", "vulnerability", "risk", "baseline", "config", "intel"} {
		t.Run(kind, func(t *testing.T) {
			k, ok := datakind.Lookup(kind)
			require.True(t, ok)
			encoded, err := json.Marshal(k)
			require.NoError(t, err)
			require.Contains(t, string(encoded), `"time_semantics":"state"`)
			for _, key := range []string{"first_seen", "last_seen", "updated_time"} {
				require.Equal(t, "TIME", k.FieldMap()[key].Type)
			}
			d := Dataset{ID: "state", Kind: kind, Operation: "blocklist.list", Time: DatasetTime{Field: "event_time"}, Map: map[string]string{"event_time": "timestamp(r.ts)", "data_type": "''"}}
			if len(k.DataTypes) > 0 {
				d.DataTypes = []string{k.DataTypes[0].Key}
				d.Map["data_type"] = "'" + k.DataTypes[0].Key + "'"
			}
			require.ErrorContains(t, d.compile(p), "now")
			d.Map["event_time"] = "now"
			require.NoError(t, d.compile(p))
			d.Time.Pushdown = map[string]any{"from": "${q.time.from}"}
			require.Error(t, d.compile(p), "snapshot time must never filter vendor history")
		})
	}
}

func TestDatasetTimeoutValidation(t *testing.T) {
	p, report := FromFiles(datasetFixture(t))
	require.Empty(t, report.Errors)
	for _, value := range []string{"garbage", "0s", "-1s", "25s"} {
		d := p.Datasets[0]
		require.NoError(t, json.Unmarshal([]byte(`{"timeout":"`+value+`"}`), &d.Limits))
		err := d.compile(p)
		if value == "25s" {
			require.NoError(t, err)
		} else {
			require.Error(t, err, value)
		}
	}
}

func TestQingtengPaginationAndDetectionTimeoutBudgets(t *testing.T) {
	p, report := Load("../../packages/hids/qingteng-hids-v5")
	require.Empty(t, report.Errors)
	for _, id := range []string{"asset-process", "asset-port", "alert-detection"} {
		d, ok := p.Dataset(id)
		require.True(t, ok)
		require.Equal(t, "25s", d.Limits.Timeout, id)
	}
}
