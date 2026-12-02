package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/audit"
	"github.com/JimWen/secfabric/internal/dal"
	"github.com/stretchr/testify/require"
)

func TestAuditCLIJSONCheckpointAndTruncation(t *testing.T) {
	config, data := cliConfig(t)
	db, err := dal.Open(dal.Config{DataDir: data})
	require.NoError(t, err)
	defer closeDB(db)
	require.NoError(t, audit.New(db).Record(t.Context(), audit.Event{ActorKind: "system", Action: "fixture", Result: "success"}))
	out, err := execute(t, "", "audit", "checkpoint", "--config", config)
	require.NoError(t, err)
	var value map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &value))
	require.Len(t, value, 3)
	require.EqualValues(t, 1, value["id"])
	file := filepath.Join(t.TempDir(), "anchor.json")
	require.NoError(t, os.WriteFile(file, []byte(out), 0600))
	out, err = execute(t, "", "audit", "verify", "--checkpoint", file, "--config", config)
	require.NoError(t, err)
	require.Contains(t, out, `"ok":true`)
	require.NoError(t, db.Exec("DELETE FROM sf_audit_log").Error)
	out, err = execute(t, "", "audit", "verify", "--checkpoint", file, "--config", config)
	require.ErrorContains(t, err, "verification failed")
	require.Contains(t, out, `"ok":false`)
	require.NoError(t, os.WriteFile(file, []byte(`{"id":0,"hash":"","ts":"0001-01-01T00:00:00Z"} {}`), 0600))
	_, err = execute(t, "", "audit", "verify", "--checkpoint", file, "--config", config)
	require.Error(t, err, "trailing JSON cannot be silently ignored")
	for _, invalid := range []string{`null`, `{}`, `{"id":0,"hash":""}`, `{"id":0,"hash":"","ts":"0001-01-01T00:00:00Z"}` + strings.Repeat(" ", 4096) + `{}`} {
		require.NoError(t, os.WriteFile(file, []byte(invalid), 0600))
		_, err = execute(t, "", "audit", "verify", "--checkpoint", file, "--config", config)
		require.Error(t, err, "all checkpoint fields must be present")
	}
}

func TestHealthcheckCommand(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusServiceUnavailable} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, "/readyz", r.URL.Path)
			w.WriteHeader(status)
		}))
		_, err := execute(t, "", "healthcheck", "--url", server.URL+"/readyz")
		server.Close()
		if status == http.StatusOK {
			require.NoError(t, err)
		} else {
			require.Error(t, err)
		}
	}
}
