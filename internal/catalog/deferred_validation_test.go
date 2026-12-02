package catalog

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDeferredRegistrationRejectsUnsupportedClaims(t *testing.T) {
	valid := func() map[string]any {
		return map[string]any{
			"id": "example__firewall", "category": "firewall",
			"vendor":  map[string]any{"id": "example", "title": map[string]any{"zh": "示例", "en": "Example"}},
			"product": map[string]any{"id": "firewall", "title": map[string]any{"zh": "防火墙", "en": "Firewall"}},
			"reason":  map[string]any{"zh": "按需迁移", "en": "Migrate on demand"},
			"sources": []string{"octobus"}, "sourceRefs": []string{"octobus@fake:services/example__firewall"},
		}
	}
	tests := map[string]func(map[string]any){
		"package path":     func(r map[string]any) { r["path"] = "firewall/example" },
		"package version":  func(r map[string]any) { r["version"] = "1.0.0" },
		"install flag":     func(r map[string]any) { r["installable"] = true },
		"mock":             func(r map[string]any) { r["mock"] = "firewall/example" },
		"blank reason":     func(r map[string]any) { r["reason"] = map[string]string{"zh": " ", "en": " "} },
		"missing product":  func(r map[string]any) { delete(r, "product") },
		"invalid identity": func(r map[string]any) { r["id"] = "../../elsewhere" },
		"category":         func(r map[string]any) { r["category"] = "unknown" },
		"blank source":     func(r map[string]any) { r["sourceRefs"] = []string{" "} },
		"missing source":   func(r map[string]any) { delete(r, "sourceRefs") },
		"unknown source":   func(r map[string]any) { r["sources"] = []string{"unsubstantiated"} },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			item := valid()
			change(item)
			data, err := json.Marshal(map[string]any{"entries": []any{item}})
			require.NoError(t, err)
			_, err = deferredRecords(data, map[string]bool{})
			require.Error(t, err)
		})
	}
	data, err := json.Marshal(map[string]any{"entries": []any{valid()}})
	require.NoError(t, err)
	records, err := deferredRecords(data, map[string]bool{})
	require.NoError(t, err)
	require.Len(t, records, 1)
	require.Nil(t, records[0].spec)
	_, err = deferredRecords(data, map[string]bool{"example__firewall": true})
	require.ErrorContains(t, err, "duplicate catalog identity")
}
