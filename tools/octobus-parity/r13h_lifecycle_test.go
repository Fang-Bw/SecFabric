package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestR13hOnDemandDoesNotIssuePersistentInstanceControl(t *testing.T) {
	if runtime.GOOS != "darwin" {
		return
	}
	for _, mode := range []string{"on-demand", "long-running"} {
		t.Run(mode, func(t *testing.T) {
			work := t.TempDir()
			writeInputDescriptor(t, work)
			writePreparationFile(t, work, "reference/services/fixture/service.json", `{"runtime":{"mode":"`+mode+`"}}`)
			binary := writePreparationFile(t, work, "fixture-cli", "#!/bin/sh\nprintf '%s\\n' \"$*\" >> calls.log\n")
			require.NoError(t, os.Chmod(binary, 0700))
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{}`)) }))
			defer server.Close()
			log, err := newSafeLog(filepath.Join(work, "gateway.log"), nil)
			require.NoError(t, err)
			defer log.Close()
			g := &gateway{binary: binary, work: work, address: strings.TrimPrefix(server.URL, "http://"), log: log}
			_, err = g.invoker(Case{Reference: Call{Service: "fixture", Method: "fixture.Service/Read"}}, 0)(context.Background(), "http://127.0.0.1:49152")
			require.NoError(t, err)
			calls, err := os.ReadFile(filepath.Join(work, "calls.log"))
			require.NoError(t, err)
			require.Equal(t, mode == "long-running", strings.Contains(string(calls), "instance stop"))
		})
	}
}

func TestR13hFailedPersistentCreateStillStopsPartialInstance(t *testing.T) {
	if runtime.GOOS != "darwin" {
		return
	}
	work := t.TempDir()
	writeInputDescriptor(t, work)
	writePreparationFile(t, work, "reference/services/fixture/service.json", `{"runtime":{"mode":"long-running"}}`)
	binary := writePreparationFile(t, work, "fixture-cli", "#!/bin/sh\nprintf '%s\\n' \"$*\" >> calls.log\ncase \"$*\" in *\"instance create\"*) exit 1;; esac\n")
	require.NoError(t, os.Chmod(binary, 0700))
	log, err := newSafeLog(filepath.Join(work, "gateway.log"), nil)
	require.NoError(t, err)
	defer log.Close()
	g := &gateway{binary: binary, work: work, log: log}
	_, err = g.invoker(Case{Reference: Call{Service: "fixture", Method: "fixture.Service/Read"}}, 0)(context.Background(), "http://127.0.0.1:49152")
	require.ErrorContains(t, err, "reference CLI instance failed")
	calls, err := os.ReadFile(filepath.Join(work, "calls.log"))
	require.NoError(t, err)
	require.Contains(t, string(calls), "instance stop")
}
