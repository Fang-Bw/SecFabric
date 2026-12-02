package datakind

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCMDBAssetFieldsAndCurrentStateColumns(t *testing.T) {
	k, ok := Lookup("asset")
	require.True(t, ok)
	require.Equal(t, "state", k.TimeSemantics)
	for _, subtype := range []string{"business", "ip_address"} {
		require.True(t, k.HasSubtype(subtype), subtype)
	}
	for _, field := range []string{"ci_id", "ci_class", "owner", "owner_group", "department", "business_name", "business_id", "environment", "criticality", "location", "contacts", "nat_ip"} {
		require.Contains(t, k.FieldMap(), field)
	}
	require.Equal(t, "ARRAY", k.FieldMap()["contacts"].Type)
	require.Equal(t, "IP", k.FieldMap()["nat_ip"].Type)
	values := []any{}
	for _, value := range k.FieldMap()["criticality"].Enum {
		values = append(values, value.Value)
	}
	require.Equal(t, []any{"critical", "high", "medium", "low"}, values)
	require.Equal(t, []string{"business_name", "ci_id", "owner", "owner_group", "criticality", "source_device"}, k.Columns("business"))
	require.Equal(t, []string{"host_ip", "host_name", "nat_ip", "owner", "location", "source_device"}, k.Columns("ip_address"))
	require.NoError(t, Validate(k))
}

func TestCMDBAssetExtensionPreservesExistingFields(t *testing.T) {
	k, ok := Lookup("asset")
	require.True(t, ok)
	for _, subtype := range []string{"host", "process", "port", "account", "software"} {
		fields := map[string]bool{}
		for _, f := range k.FieldsFor(subtype) {
			fields[f.Key] = true
		}
		for _, key := range []string{"pname", "ppname", "cmdline", "euser", "pid", "ppid", "file_path", "file_md5"} {
			require.True(t, fields[key], subtype+"/"+key)
		}
	}
	for _, subtype := range []string{"business", "ip_address"} {
		fields := map[string]bool{}
		for _, f := range k.FieldsFor(subtype) {
			fields[f.Key] = true
		}
		require.True(t, fields["updated_time"], subtype)
		require.True(t, fields["first_seen"], subtype)
		require.True(t, fields["last_seen"], subtype)
	}
}
