package pkgtest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func runnerPackage() *pkgspec.Package {
	return &pkgspec.Package{Connector: pkgspec.Connector{HTTP: pkgspec.HTTP{BaseURL: "http://must-not-be-used.invalid"}, Auth: pkgspec.Auth{Type: "none"}}, Operations: []pkgspec.Operation{{ID: "read", Input: pkgspec.Schema{"type": "object"}, Request: pkgspec.Request{Method: "GET", Path: "/read"}}}, Cases: []pkgspec.TestCase{{Name: "read", Operation: "read", Secret: map[string]any{"password": "fake-secret"}, Mock: []pkgspec.MockRule{{Match: pkgspec.MockMatch{Method: "GET", Path: "/read"}, Respond: pkgspec.MockResponse{Status: 200, Body: map[string]any{"ok": true}}}}, Expect: pkgspec.Expect{Success: true, Assert: "output.ok"}}}}
}
func TestRunnerFailureModesAndOfflineTransport(t *testing.T) {
	var hits atomic.Int32
	outside := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer outside.Close()
	p := runnerPackage()
	p.Connector.HTTP.BaseURL = outside.URL
	report := Run(context.Background(), p, "")
	require.True(t, report.Success)
	require.Zero(t, hits.Load())
	p.Cases[0].Expect.Assert = "false"
	require.False(t, Run(context.Background(), p, "").Success)
	p = runnerPackage()
	p.Cases[0].Mock[0].Match.Path = "/other"
	r := Run(context.Background(), p, "")
	require.False(t, r.Success)
	require.Contains(t, r.Cases[0].Message, "unmatched")
	p = runnerPackage()
	p.Cases[0].Mock[0].Times = new(int)
	*p.Cases[0].Mock[0].Times = 2
	require.False(t, Run(context.Background(), p, "").Success)
	p = runnerPackage()
	p.Cases[0].Mock[0].Respond.Status = 400
	p.Cases[0].Expect = pkgspec.Expect{Success: false, Code: "SF_UPSTREAM_HTTP"}
	require.True(t, Run(context.Background(), p, "").Success)
	p.Cases[0].Expect.Code = "SF_OTHER"
	require.False(t, Run(context.Background(), p, "").Success)
	p = runnerPackage()
	p.Probe = pkgspec.Probe{Operation: "read", Assert: "false"}
	require.False(t, Run(context.Background(), p, "").Success)
	p = runnerPackage()
	p.Cases[0].Expect.Assert = "output.missing['fake-secret']"
	r = Run(context.Background(), p, "")
	require.False(t, r.Success)
	require.NotContains(t, r.Cases[0].Message, "fake-secret")
}

func TestRunnerResultAssertionsAndProbeVersion(t *testing.T) {
	p := runnerPackage()
	p.Operations[0].Response = pkgspec.Response{Data: "resp.body", Items: "[resp.body]", Total: "1"}
	p.Cases[0].Expect.Assert = "result.data.ok && output.ok && result.items.size() == 1 && result.total == 1 && result.status == 200 && result.latencyMs >= 0 && !result.truncated && result.pages == 1"
	p.Probe = pkgspec.Probe{Operation: "read", Assert: "result.data.ok", VersionExpr: "string(result.data.ok)"}
	report := Run(context.Background(), p, "")
	require.True(t, report.Success, "%+v", report.Cases)
	p.Probe.VersionExpr = "result.data.missing"
	report = Run(context.Background(), p, "")
	require.False(t, report.Success)
	require.Contains(t, report.Cases[0].Message, "missing")
}

func TestRunnerExposesResultRedactionFlag(t *testing.T) {
	p := runnerPackage()
	p.Cases[0].Mock[0].Respond.Body = map[string]any{"token": "fake-secret"}
	p.Cases[0].Expect.Assert = "result.redacted && result.data.token == '***'"
	report := Run(context.Background(), p, "")
	require.True(t, report.Success, "%+v", report.Cases)
}

func TestReadonlyCapabilityCasesExecuteRealMocks(t *testing.T) {
	p := runnerPackage()
	p.Operations[0].Kind = "readonly"
	p.Bindings = []pkgspec.Binding{{Capability: "device.health", Steps: []pkgspec.Step{{ID: "read", Operation: "read"}}, Output: map[string]any{"status": "ok", "version": "1.0.0", "raw": "${steps.read.data}"}}}
	p.Cases[0].Operation = ""
	p.Cases[0].Capability = "device.health"
	p.Cases[0].Expect.Assert = "result.data.raw.ok && output.version == '1.0.0'"
	report := Run(context.Background(), p, "")
	require.True(t, report.Success, "%+v", report.Cases)
	require.Equal(t, "PASS", report.Cases[0].Status)
	p.Cases[0].Mock[0].Match.Path = "/wrong"
	report = Run(context.Background(), p, "")
	require.False(t, report.Success)
	require.Equal(t, "FAIL", report.Cases[0].Status)
}
