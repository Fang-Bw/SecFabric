package restful

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestR11bDataKindsAuditDefaultColumns(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	token, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"fake-column-token","scopes":["data:search"]}`, 200)
	for _, prefix := range []string{"/api/v1", "/oapi/v1"} {
		t.Run(prefix, func(t *testing.T) {
			headers := []string{}
			if prefix == "/oapi/v1" {
				headers = []string{"Authorization", "Bearer " + token["secret"].(string)}
			}
			kinds, _ := f.request("GET", prefix+"/data/kinds", "", 200, headers...)
			kind := dictionaryItem(t, kinds["items"].([]any), "event")
			audit := dictionaryItem(t, kind["data_types"].([]any), "audit")
			require.Equal(t, []any{"event_time", "operator", "operator_ip", "action", "object", "result", "source_device"}, audit["default_columns"])
		})
	}
}

func dictionaryItem(t *testing.T, items []any, key string) map[string]any {
	t.Helper()
	for _, raw := range items {
		item := raw.(map[string]any)
		if item["key"] == key {
			return item
		}
	}
	t.Fatalf("dictionary item %q not found", key)
	return nil
}
