package datakind

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestConfigurationMetricAndAuditDictionary(t *testing.T) {
	for key, columns := range map[string][]string{"config": {"event_time", "config_type", "object_name", "enabled", "summary", "source_device"}, "metric": {"event_time", "metric_name", "dimension", "dimension_value", "value", "unit", "source_device"}} {
		k, ok := Lookup(key)
		require.True(t, ok, key)
		require.False(t, k.Reserved)
		require.Equal(t, columns, k.Columns())
		for _, field := range k.Fields {
			require.NotEmpty(t, field.Title["zh"])
			require.NotEmpty(t, field.Title["en"])
			require.Equal(t, Operators(field.Type), field.Operators)
		}
	}
	config, _ := Lookup("config")
	require.Equal(t, "JSON", config.FieldMap()["attributes"].Type)
	for _, subtype := range []string{"route", "dns", "interface", "vpn", "object", "log_forward", "ntp", "ha"} {
		require.True(t, config.HasSubtype(subtype), "historical configuration subtypes remain supported")
		require.Contains(t, enumStrings(config.FieldMap()["config_type"]), subtype)
	}
	metric, _ := Lookup("metric")
	require.Equal(t, "NUMBER", metric.FieldMap()["value"].Type)
	require.NotEmpty(t, metric.FieldMap()["metric_name"].Enum)
	event, _ := Lookup("event")
	require.True(t, event.HasSubtype("audit"))
	fields := event.FieldMap()
	for _, key := range []string{"operator", "operator_ip", "action", "object", "result", "detail"} {
		require.Contains(t, fields, key)
		require.Contains(t, fields[key].DataTypes, "audit")
	}
	_, ok := Lookup("cloud_config")
	require.False(t, ok, "cloud_config is replaced by config")
}
