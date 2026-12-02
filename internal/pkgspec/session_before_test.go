package pkgspec

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func beforeFiles(t *testing.T, before []map[string]any) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	for name, data := range validFiles() {
		files[name] = []byte(data)
	}
	connector := map[string]any{
		"transport": "http", "http": map[string]any{"baseURL": "${config.base_url}"}, "credentials": map[string]any{"type": "object"},
		"auth": map[string]any{"type": "session", "session": map[string]any{
			"before": before,
			"login":  map[string]any{"method": "POST", "path": "/login", "body": map[string]any{"challenge": "${auth.challenge}"}, "extract": map[string]string{"token": "resp.body.token"}},
			"apply":  map[string]any{"headers": map[string]any{"Authorization": "${auth.token}"}}, "reloginWhen": "resp.status == 401",
		}},
	}
	encoded, err := json.Marshal(connector)
	require.NoError(t, err)
	files["connector.yaml"] = encoded
	return files
}

func beforeRequest() map[string]any {
	return map[string]any{"method": "GET", "path": "/challenge", "query": map[string]any{"user": "${config.username}"}, "headers": map[string]any{"Accept": "application/json"}, "body": nil, "success": "resp.status == 200", "extract": map[string]string{"challenge": "resp.body.challenge"}}
}

func TestSessionBeforeStoredFilesRoundTrip(t *testing.T) {
	files := beforeFiles(t, []map[string]any{beforeRequest()})
	p, report := FromFiles(files)
	require.Empty(t, report.Errors, report.String())
	raw, err := json.Marshal(p.Connector.Auth.Session)
	require.NoError(t, err)
	var restored map[string]any
	require.NoError(t, json.Unmarshal(raw, &restored))
	require.Len(t, restored["before"], 1)
	again, report := FromFiles(p.Files)
	require.Empty(t, report.Errors, report.String())
	require.Equal(t, p.Connector, again.Connector)
	require.Equal(t, p.Digest, again.Digest)
}

func TestSessionBeforeExpressionTraversalAndLimits(t *testing.T) {
	for _, field := range []string{"method", "path", "query", "headers", "body", "success", "extract"} {
		t.Run(field, func(t *testing.T) {
			step := beforeRequest()
			switch field {
			case "success":
				step[field] = "secret.password == 'fake'"
			case "extract":
				step[field] = map[string]string{"token": "secret.password"}
			case "query", "headers":
				step[field] = map[string]any{"bad": "${resp.body}"}
			default:
				step[field] = "${resp.body}"
			}
			_, report := FromFiles(beforeFiles(t, []map[string]any{step}))
			require.Contains(t, report.String(), "auth.session.before[0]."+field)
			require.Contains(t, report.String(), "expression")
		})
	}
	for _, field := range []string{"method", "path", "extract"} {
		step := beforeRequest()
		delete(step, field)
		_, report := FromFiles(beforeFiles(t, []map[string]any{step}))
		require.NotEmpty(t, report.Errors, field)
	}
	steps := make([]map[string]any, 9)
	for i := range steps {
		steps[i] = beforeRequest()
	}
	_, report := FromFiles(beforeFiles(t, steps))
	require.NotEmpty(t, report.Errors)
	require.True(t, strings.Contains(report.String(), "before"), report.String())
}
