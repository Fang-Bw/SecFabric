package pkgtest

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSanitizeFixtureValue(t *testing.T) {
	raw := map[string]any{
		"host_ip":       "10.88.12.34",
		"public_ip":     "114.114.114.114",
		"doc_ip":        "192.0.2.31",
		"ipv6":          "2400:da00::88",
		"email":         "alice.ops@corp.internal",
		"base_url":      "https://edr-prod.internal:8443/api/v1/events",
		"password":      "SuperSecret123!",
		"api_token":     "tok-live-abcdef123456",
		"event_time":    "2026-10-08T03:35:00Z",
		"doris_time":    "2026-10-08 11:35:00.000",
		"severity":      3,
		"enabled":       true,
		"nullable_note": nil,
		"data_type":     "process_start",
		"nested": []any{
			map[string]any{"src_ip": "172.16.5.9", "authorization": "Bearer xyz"},
		},
	}

	sanitized := SanitizeFixtureMap(raw)
	require.NotEqual(t, raw["host_ip"], sanitized["host_ip"])
	require.Contains(t, sanitized["host_ip"], "192.0.2.")
	require.Contains(t, sanitized["public_ip"], "192.0.2.")
	require.Equal(t, "192.0.2.31", sanitized["doc_ip"])
	require.Contains(t, sanitized["ipv6"], "2001:db8::")
	require.Contains(t, sanitized["email"], "@example.invalid")
	require.NotContains(t, sanitized["email"], "corp.internal")
	require.Equal(t, "https://", sanitized["base_url"].(string)[:8])
	require.Contains(t, sanitized["base_url"], ".example")
	require.NotContains(t, sanitized["base_url"], "edr-prod.internal")
	require.Contains(t, sanitized["password"], "fake-redacted-")
	require.Contains(t, sanitized["api_token"], "fake-redacted-")
	require.Equal(t, "2026-10-08T03:35:00Z", sanitized["event_time"])
	require.Equal(t, "2026-10-08 11:35:00.000", sanitized["doris_time"])
	require.Equal(t, 3, sanitized["severity"])
	require.Equal(t, true, sanitized["enabled"])
	require.Nil(t, sanitized["nullable_note"])
	require.Equal(t, "process_start", sanitized["data_type"])

	nestedItem := sanitized["nested"].([]any)[0].(map[string]any)
	require.Contains(t, nestedItem["src_ip"], "192.0.2.")
	require.Contains(t, nestedItem["authorization"], "fake-redacted-")

	// Deterministic across repeated runs and never mutates caller's map.
	require.Equal(t, sanitized, SanitizeFixtureMap(raw))
	require.Equal(t, "10.88.12.34", raw["host_ip"])
}
