package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestR13hReferenceSetupUsesOnlyThisSessionAndRedactsDerivedValues(t *testing.T) {
	if runtime.GOOS != "darwin" {
		return // The launcher refuses unsupported platforms in isolation_test.go.
	}
	work := t.TempDir()
	writeInputDescriptor(t, work)
	path := filepath.Join(work, "case.json")
	raw := `{"name":"setup","sourceRef":"octobus@1234567:services/fixture#Read","reference":{"service":"fixture","method":"fixture.Service/Read","input":{"token":{"$setup":"/1/token"}},"config":{},"setup":[{"method":"fixture.Service/Login","input":{}},{"method":"fixture.Service/Refresh","input":{"token":{"$setup":"/0/token"}}}]},"sfp":{"operation":"read"},"upstream":[{"method":"GET","path":"/items","body":{}}]}`
	require.NoError(t, os.WriteFile(path, []byte(raw), 0600))
	c, err := readCase(path)
	require.NoError(t, err)
	var material [20]byte
	_, err = rand.Read(material[:])
	require.NoError(t, err)
	token := "fake-session-" + hex.EncodeToString(material[:])
	var received []any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input map[string]any
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "decode input", 400)
			return
		}
		received = append(received, input["token"])
		_ = json.NewEncoder(w).Encode(map[string]any{"token": token})
	}))
	defer server.Close()
	binary := filepath.Join(work, "fixture-cli")
	require.NoError(t, os.WriteFile(binary, []byte("#!/bin/sh\nexit 0\n"), 0700))
	log, err := newSafeLog(filepath.Join(work, "gateway.log"), []Case{c})
	require.NoError(t, err)
	g := &gateway{binary: binary, work: work, address: strings.TrimPrefix(server.URL, "http://"), log: log}
	output, err := g.invoker(c, 0)(context.Background(), "http://127.0.0.1:49152")
	require.NoError(t, err)
	require.Equal(t, []any{nil, token, token}, received)
	_, err = fmt.Fprintln(log, "reference output:", token)
	require.NoError(t, err)
	require.NoError(t, log.Close())
	report := filepath.Join(work, "report.json")
	require.NoError(t, writeReport(report, RunReport{Cases: []CaseResult{{Reference: &Observation{Output: output}, Error: token}}}, []Case{c}, nil))
	for _, file := range []string{report, filepath.Join(work, "gateway.log")} {
		content, err := os.ReadFile(file)
		require.NoError(t, err)
		require.NotContains(t, string(content), token)
	}
	// Re-reading the same fixture starts a separate case with no retained values.
	fresh, err := readCase(path)
	require.NoError(t, err)
	fresh.Reference.Setup = nil
	_, err = g.invoker(fresh, 1)(context.Background(), "http://127.0.0.1:49152")
	require.ErrorContains(t, err, "setup reference")
	require.Len(t, received, 3, "unresolved references must fail before the tested RPC")
}
