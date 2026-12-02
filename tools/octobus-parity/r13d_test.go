package main

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestRequestLevelComparesSetupCallsAndPreservesOutputDifferences(t *testing.T) {
	for _, wrong := range []bool{false, true} {
		p := &pkgspec.Package{Connector: pkgspec.Connector{HTTP: pkgspec.HTTP{BaseURL: "${config.base_url}"}, Auth: pkgspec.Auth{Type: "none"}}, Operations: []pkgspec.Operation{
			{ID: "prepare", Kind: "readonly", Request: pkgspec.Request{Method: "GET", Path: "/prepare", Query: map[string]any{"mode": "full"}}},
			{ID: "read", Kind: "readonly", Request: pkgspec.Request{Method: "GET", Path: "/read"}},
		}}
		c := Case{Name: "workflow", SFP: SFPCall{Operation: "read", Setup: []SFPSetup{{Operation: "prepare"}}}, Upstream: []Route{{Method: "GET", Path: "/prepare", Status: 200, Body: map[string]any{"ok": true}}, {Method: "GET", Path: "/read", Status: 200, Body: map[string]any{"id": "fixture"}}}}
		result := runCase(context.Background(), p, c, func(ctx context.Context, base string) (any, error) {
			mode := "full"
			if wrong {
				mode = "partial"
			}
			response, err := http.Get(base + "/prepare?mode=" + mode)
			if err != nil {
				return nil, err
			}
			response.Body.Close()
			response, err = http.Get(base + "/read")
			if err != nil {
				return nil, err
			}
			defer response.Body.Close()
			var value any
			err = json.NewDecoder(response.Body).Decode(&value)
			return map[string]any{"wrapper": value}, err
		})
		require.Empty(t, result.Error)
		require.False(t, result.SemanticEqual)
		require.Equal(t, !wrong, result.RequestEqual)
		require.Equal(t, []string{"prepare"}, result.SetupOperations)
		require.NotEmpty(t, result.Differences)
	}
}

func TestRequestLevelRequiresAllMappedOperationsAndFullWorkflow(t *testing.T) {
	p := &pkgspec.Package{Datasets: []pkgspec.Dataset{{Operation: "read"}}, Bindings: []pkgspec.Binding{{Steps: []pkgspec.Step{{Operation: "write"}}, Verify: &pkgspec.Verify{Operation: "verify"}, Rollback: []pkgspec.Step{{Operation: "undo"}}}}}
	observation := &Observation{Requests: []RecordedRequest{{Method: "POST", Path: "/login"}, {Method: "GET", Path: "/read"}}}
	c := CaseResult{Operation: "read", Status: "different", Reference: observation, SFP: observation, Differences: []Difference{{Path: "/output/items", Kind: "missing"}}}
	require.True(t, requestEquivalent(c))
	c.Differences = append(c.Differences, Difference{Path: "/requests/0/body", Kind: "value"})
	require.False(t, requestEquivalent(c), "a login or workflow step cannot be ignored")
	c.Differences = c.Differences[:1]
	report := RunReport{Cases: []CaseResult{c}, ReferenceUnchanged: true}
	assessRequests(p, &report)
	require.False(t, report.AllMappedRequestsEqual)
	for _, name := range []string{"write", "verify", "undo"} {
		next := c
		next.Operation = name
		report.Cases = append(report.Cases, next)
	}
	assessRequests(p, &report)
	require.True(t, report.AllMappedRequestsEqual)
	require.Equal(t, "octobus-request", report.Verification)
	report.Cases[1].Status = "error"
	assessRequests(p, &report)
	require.False(t, report.AllMappedRequestsEqual)
	report.Cases[1] = c
	report.Cases[1].Operation = "write"
	report.Cases[1].AppliedRules = []Rule{{ID: "sign", Type: "signature-recompute"}}
	require.False(t, requestEquivalent(report.Cases[1]), "signature normalization requires proof")
	report.Cases[1].SignatureProofs = []SignatureProof{{RuleID: "sign", ReferenceValid: true, SFPValid: true}}
	require.True(t, requestEquivalent(report.Cases[1]))
	report.Cases[1].SignatureProofs[0].SFPValid = false
	require.False(t, requestEquivalent(report.Cases[1]))
}
