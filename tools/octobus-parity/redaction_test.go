package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func redactionCase() Case {
	return Case{Reference: Call{Config: map[string]any{"username": "fake-reference-user"}, Secret: map[string]any{"password": "fake-reference/p@ss+\" word", "nested": map[string]any{"token": "fake-nested-reference-key"}, "list": []any{"fake-reference-list-secret"}}}, SFP: SFPCall{Config: map[string]any{"username": "fake-sfp-user"}, Secret: map[string]any{"password": "fake-sfp-password"}}}
}

func sensitiveVariants(c Case) []string {
	password := c.Reference.Secret["password"].(string)
	escaped, _ := json.Marshal(password)
	return []string{password, "fake-nested-reference-key", "fake-reference-list-secret", "fake-sfp-password", url.QueryEscape(password), url.PathEscape(password), base64.StdEncoding.EncodeToString([]byte(password)), base64.RawURLEncoding.EncodeToString([]byte(password)), base64.StdEncoding.EncodeToString([]byte("fake-reference-user:" + password)), base64.StdEncoding.EncodeToString([]byte("fake-sfp-user:fake-sfp-password")), string(escaped[1 : len(escaped)-1])}
}

func TestReportRedactsBothNestedSecretTreesAndCredentialEncodings(t *testing.T) {
	c := redactionCase()
	values := sensitiveVariants(c)
	observation := &Observation{Requests: []RecordedRequest{{Method: "POST", Path: "/objects", Headers: map[string][]string{"authorization": {"Basic " + values[8]}}, Body: map[string]any{"nested": values}}}, Output: map[string]any{"echo": values}}
	report := RunReport{Status: "failed", Cases: []CaseResult{{Name: "synthetic-secret-difference", Status: "different", Error: strings.Join(values, " | "), Reference: observation, SFP: observation, Masks: []Mask{{Path: "/output/echo", Reason: values[1]}}, Differences: []Difference{{Path: "/requests/0/headers/authorization/0", Reference: values[8], SFP: values[9], Kind: "value"}}}}}
	path := filepath.Join(t.TempDir(), "report.json")
	require.NoError(t, writeReport(path, report, []Case{c}, nil))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assertSecretsAbsent(t, string(data), values)
	var saved RunReport
	require.NoError(t, json.Unmarshal(data, &saved))
	require.Equal(t, "different", saved.Cases[0].Status)
	require.Len(t, saved.Cases[0].Differences, 1)
	require.Equal(t, "/requests/0/headers/authorization/0", saved.Cases[0].Differences[0].Path)
	require.Contains(t, string(data), "***")
	// Redaction is an output boundary, not an in-place rewrite of evidence.
	require.Equal(t, values[8], report.Cases[0].Differences[0].Reference)
}

func TestCredentialDifferenceSurvivesComparisonBeforeReportRedaction(t *testing.T) {
	c := Case{Name: "credential-mismatch", Reference: Call{Secret: map[string]any{"token": "fake-reference-bearer-token"}}, SFP: SFPCall{Operation: "objects", Secret: map[string]any{"token": "fake-sfp-bearer-token"}}, Upstream: []Route{{Method: "GET", Path: "/objects", Body: map[string]any{"ok": true}}}}
	p := &pkgspec.Package{Connector: pkgspec.Connector{HTTP: pkgspec.HTTP{BaseURL: "${config.base_url}"}, Auth: pkgspec.Auth{Type: "bearer", Bearer: pkgspec.BearerAuth{Token: "${secret.token}"}}}, Operations: []pkgspec.Operation{{ID: "objects", Kind: "readonly", Request: pkgspec.Request{Method: "GET", Path: "/objects"}, Response: pkgspec.Response{Data: "resp.body"}}}}
	result := runCase(context.Background(), p, c, func(ctx context.Context, upstream string) (any, error) {
		r, err := http.NewRequestWithContext(ctx, "GET", upstream+"/objects", nil)
		if err != nil {
			return nil, err
		}
		r.Header.Set("Authorization", "Bearer "+c.Reference.Secret["token"].(string))
		response, err := http.DefaultClient.Do(r)
		if err != nil {
			return nil, err
		}
		defer response.Body.Close()
		var out any
		err = decodeJSON(response.Body, &out)
		return out, err
	})
	require.Empty(t, result.Error)
	require.Equal(t, "different", result.Status)
	require.Len(t, result.Differences, 1)
	require.Equal(t, "/requests/0/headers/authorization/0", result.Differences[0].Path)
	path := filepath.Join(t.TempDir(), "report.json")
	require.NoError(t, writeReport(path, RunReport{Status: "failed", Cases: []CaseResult{result}}, []Case{c}, nil))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assertSecretsAbsent(t, string(data), []string{"fake-reference-bearer-token", "fake-sfp-bearer-token"})
}

func TestGatewayLogRedactsAcrossWritesBeforePersisting(t *testing.T) {
	c := redactionCase()
	values := sensitiveVariants(c)
	path := filepath.Join(t.TempDir(), "gateway.log")
	log, err := newSafeLog(path, []Case{c})
	require.NoError(t, err)
	text := "reference output " + strings.Join(values, " | ") + "\n"
	for _, character := range text {
		_, err = fmt.Fprint(log, string(character))
		require.NoError(t, err)
	}
	if data, err := os.ReadFile(path); err == nil {
		require.Empty(t, data, "unredacted bytes must never be persisted")
	}
	require.NoError(t, log.Close())
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assertSecretsAbsent(t, string(data), values)
	require.Contains(t, string(data), "***")
}

func TestURLComponentAndNestedBasicCredentialsAreRedacted(t *testing.T) {
	c := Case{Reference: Call{Secret: map[string]any{"accounts": []any{map[string]any{"username": "fake-nested-user", "password": "fake/nested password+value"}}}}}
	values := []string{strings.ReplaceAll(url.QueryEscape("fake/nested password+value"), "+", "%20"), base64.StdEncoding.EncodeToString([]byte("fake-nested-user:fake/nested password+value"))}
	assertSecretsAbsent(t, string(redactLog([]byte(strings.Join(values, "\n")), []Case{c})), values)
}

func assertSecretsAbsent(t *testing.T, text string, values []string) {
	t.Helper()
	for _, value := range values {
		require.NotContains(t, text, value)
		encoded, _ := json.Marshal(value)
		require.NotContains(t, text, string(encoded[1:len(encoded)-1]))
	}
}

func TestReferenceServiceDiagnosticsAreRedacted(t *testing.T) {
	root, out := t.TempDir(), t.TempDir()
	dir := filepath.Join(root, "state", "instances", "fixture")
	require.NoError(t, os.MkdirAll(dir, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "stderr.log"), []byte("missing module; fake-diagnostic-secret"), 0600))
	cases := []Case{{Reference: Call{Secret: map[string]any{"token": "fake-diagnostic-secret"}}}}
	require.NoError(t, copyRuntimeLogs(root, out, cases))
	data, err := os.ReadFile(filepath.Join(out, "state", "instances", "fixture", "stderr.log"))
	require.NoError(t, err)
	require.Contains(t, string(data), "missing module")
	require.NotContains(t, string(data), "fake-diagnostic-secret")
}

func TestReportReplacesLocalRootsWithPlaceholders(t *testing.T) {
	work := t.TempDir()
	reference := filepath.Join(t.TempDir(), "octobus")
	require.NoError(t, os.MkdirAll(reference, 0700))
	resolvedWork, err := filepath.EvalSymlinks(work)
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), "report.json")
	result := CaseResult{Name: "missing-module", Status: "error",
		Error: "Cannot find package '" + resolvedWork + "/reference/node_modules/undici' imported from " + reference + "/services/x/index.js"}
	roots := localRoots(map[string]string{work: "$PARITY_WORK", reference: "$OCTOBUS_REFERENCE"})
	require.NoError(t, writeReport(path, RunReport{Status: "failed", Cases: []CaseResult{result}}, nil, roots))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NotContains(t, string(data), work)
	require.NotContains(t, string(data), resolvedWork)
	require.NotContains(t, string(data), reference)
	require.Contains(t, string(data), "$PARITY_WORK/reference/node_modules/undici")
	require.Contains(t, string(data), "$OCTOBUS_REFERENCE/services/x/index.js")
}
