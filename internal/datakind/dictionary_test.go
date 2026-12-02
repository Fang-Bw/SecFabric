package datakind

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDictionaryCoverageAndDocument(t *testing.T) {
	kinds, err := Load()
	require.NoError(t, err)
	require.Len(t, kinds, 12)
	for _, k := range kinds {
		require.NoError(t, Validate(k))
		if k.Reserved {
			require.Empty(t, k.Fields)
			continue
		}
		fields := k.FieldMap()
		for _, key := range []string{"event_time", "kind", "data_type", "severity", "source_device_id", "source_device", "source_vendor", "source_product", "host_ip", "host_name", "os_type", "vendor_type", "raw"} {
			require.Contains(t, fields, key)
		}
		require.Empty(t, Operators("JSON"))
		for _, subtype := range k.DataTypes {
			f := k.FieldsFor(subtype.Key)
			require.GreaterOrEqual(t, len(f), 15)
			limit := 40
			if k.Key == "asset" && subtype.Key == "host" {
				limit = 48 // R21 adds 12 ownership fields without removing existing fields.
			}
			require.LessOrEqual(t, len(f), limit)
		}
	}
	b, err := os.ReadFile("../../docs/spec/data-kinds-v1.md")
	require.NoError(t, err)
	require.Equal(t, string(b), Markdown(kinds))
}
func TestDictionaryValidation(t *testing.T) {
	base := func() Kind {
		return Kind{Key: "test", Title: Localized{"zh": "测试", "en": "Test"}, Fields: []Field{{Key: "name", Title: Localized{"zh": "名称", "en": "Name"}, Type: "STRING", Tier: "core"}}}
	}
	for _, tc := range []struct {
		name string
		edit func(*Kind)
	}{
		{"duplicate", func(k *Kind) { k.Fields = append(k.Fields, k.Fields[0]) }},
		{"type", func(k *Kind) { k.Fields[0].Type = "invalid" }},
		{"tier", func(k *Kind) { k.Fields[0].Tier = "invalid" }},
		{"title", func(k *Kind) { delete(k.Fields[0].Title, "zh") }},
		{"enum type", func(k *Kind) {
			k.Fields[0].Enum = []EnumValue{{Value: 2, Title: Localized{"zh": "值", "en": "Value"}}}
		}},
		{"enum title", func(k *Kind) { k.Fields[0].Enum = []EnumValue{{Value: "x", Title: Localized{"zh": "值"}}} }},
		{"enum duplicate", func(k *Kind) {
			v := EnumValue{Value: "x", Title: Localized{"zh": "值", "en": "Value"}}
			k.Fields[0].Enum = []EnumValue{v, v}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) { k := base(); tc.edit(&k); require.Error(t, Validate(k)) })
	}
	require.NoError(t, Validate(base()))
}
