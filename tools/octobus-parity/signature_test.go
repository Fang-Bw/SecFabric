package main

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSignatureRecomputeChecksActualBytesAndPreservesSemantics(t *testing.T) {
	// HRESS signatures cover the body digest, including member order.
	secret := map[string]any{"secret_id": "fake-id", "secret_key": "fake-secret"}
	rule := Rule{ID: "hress-bytes", Type: "signature-recompute", Algorithm: "hress", Reason: "HRESS signs transmitted bytes"}
	makeRequest := func(body string) RecordedRequest {
		r, err := http.NewRequest("POST", "http://127.0.0.1:12345/api/test", strings.NewReader(body))
		require.NoError(t, err)
		r.Header.Set("Content-Type", "application/json; charset=utf-8")
		r.Header.Set("Content-MD5", digestMD5(body))
		r.Header.Set("Authorization", hressSignature("fake-id", "fake-secret", "1234567890", "POST", "/api/test", body))
		got, err := recordRequest(r)
		require.NoError(t, err)
		return got
	}
	left := Observation{Requests: []RecordedRequest{makeRequest(`{"a":1,"b":2}`)}}
	right := Observation{Requests: []RecordedRequest{makeRequest(`{"b":2,"a":1}`)}}
	a, b, proofs, err := recomputeSignatures(context.Background(), left, right, secret, []Rule{rule})
	require.NoError(t, err)
	require.Len(t, proofs, 1)
	diffs, err := compare(a, b, nil)
	require.NoError(t, err)
	require.Empty(t, diffs)
	require.NotEqual(t, left.Requests[0].Headers["authorization"], right.Requests[0].Headers["authorization"])
	right.Requests[0].RawBody = `{"b":3,"a":1}`
	_, _, _, err = recomputeSignatures(context.Background(), left, right, secret, []Rule{rule})
	require.Error(t, err)
	right.Requests[0] = makeRequest(`{"b":3,"a":1}`)
	_, _, _, err = recomputeSignatures(context.Background(), left, right, secret, []Rule{rule})
	require.Error(t, err)
	right.Requests[0] = makeRequest(`{"b":2,"a":1}`)
	right.Requests[0].Headers["authorization"] = []string{"forged"}
	_, _, _, err = recomputeSignatures(context.Background(), left, right, secret, []Rule{rule})
	require.Error(t, err)
}

func TestSignatureRuleRequiresActualSigningContext(t *testing.T) {
	rule := Rule{ID: "signed", Type: "signature-recompute", Algorithm: "hress", Reason: "must verify bytes"}
	_, err := compareSemantic(map[string]any{}, map[string]any{}, []Rule{rule}, nil)
	require.Error(t, err)
	err = validateRule(Rule{Type: "ignore-header", Header: "accept", Algorithm: "hress"})
	require.Error(t, err)
}
