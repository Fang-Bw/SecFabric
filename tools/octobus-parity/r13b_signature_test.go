package main

import (
	"context"
	"github.com/stretchr/testify/require"
	"net/http"
	"strings"
	"testing"
)

func TestSessionSignatureProofsRejectTampering(t *testing.T) {
	for _, tc := range []struct{ algorithm, path, signature string }{
		{"qingteng-sha1", "/external/api/isolate", "dd56440cdc2fe148fdf1f716d4a7a5eb995a5e7a"},
		{"nsfocus-waf-v3", "/rest/v3/ipblock", "c66b6be29fab0617b5632b8977d784ca49259eb1"},
	} {
		t.Run(tc.algorithm, func(t *testing.T) {
			r, err := http.NewRequest("POST", "http://127.0.0.1:45678"+tc.path, strings.NewReader(`{"a":1,"b":2}`))
			require.NoError(t, err)
			r.Header.Set("Authorization", "Bearer fake-token")
			r.Header.Set("Timestamp", "1700000000")
			if tc.algorithm == "qingteng-sha1" {
				r.Header.Set("comId", "fake-com")
				r.Header.Set("sign", tc.signature)
			} else {
				r.Header.Set("Nonce", "0123456789")
				r.Header.Set("Signature", tc.signature)
			}
			recorded, err := recordRequest(r)
			require.NoError(t, err)
			secret := map[string]any{"session_com_id": "fake-com", "session_token": "fake-token", "session_sign_key": "fake-sign-key"}
			rule := Rule{ID: "session-proof", Type: "signature-recompute", Algorithm: tc.algorithm, Reason: "Check exact request bytes with fixed synthetic login response"}
			left := Observation{Requests: []RecordedRequest{recorded}}
			_, _, proofs, err := recomputeSignatures(context.Background(), left, left, secret, []Rule{rule})
			require.NoError(t, err)
			require.Len(t, proofs, 1)
			for _, mutation := range []string{"body", "token", "signing-key", "time"} {
				wrong := recorded
				wrong.Headers = map[string][]string{}
				for k, v := range recorded.Headers {
					wrong.Headers[k] = append([]string{}, v...)
				}
				creds := copyMap(secret)
				switch mutation {
				case "body":
					wrong.RawBody = `{"b":2,"a":1}`
				case "token":
					wrong.Headers["authorization"] = []string{"Bearer other"}
				case "signing-key":
					creds["session_sign_key"] = "other"
				case "time":
					wrong.Headers["timestamp"] = []string{"1700000001"}
				}
				_, _, _, err = recomputeSignatures(context.Background(), left, Observation{Requests: []RecordedRequest{wrong}}, creds, []Rule{rule})
				require.Error(t, err, mutation)
			}
		})
	}
}

func TestQingtengSignatureUsesDecodedSortedQuery(t *testing.T) {
	r, err := http.NewRequest("GET", "http://127.0.0.1:45678/external/api/assets/host/linux?ip=192.0.2.41", http.NoBody)
	require.NoError(t, err)
	r.Header.Set("Authorization", "Bearer fake-token")
	r.Header.Set("Timestamp", "1700000000")
	r.Header.Set("comId", "fake-com")
	r.Header.Set("sign", "c709291490e350b1ec4ac99d7dba344d9f05ee33")
	got, err := recordRequest(r)
	require.NoError(t, err)
	_, err = verifySignature("qingteng-sha1", got, map[string]any{"session_com_id": "fake-com", "session_token": "fake-token", "session_sign_key": "fake-sign-key"})
	require.NoError(t, err)
	got.Query["ip"] = []string{"192.0.2.42"}
	_, err = verifySignature("qingteng-sha1", got, map[string]any{"session_com_id": "fake-com", "session_token": "fake-token", "session_sign_key": "fake-sign-key"})
	require.Error(t, err)
}

func TestNSFocusQuerySignaturePreservesJavaScriptJSONCharacters(t *testing.T) {
	r, err := http.NewRequest("GET", "http://127.0.0.1:45678/rest/v3/ipblock?search=%3Ctag%3E%26value", http.NoBody)
	require.NoError(t, err)
	r.Header.Set("Authorization", "Bearer fake-token")
	r.Header.Set("Timestamp", "1700000000")
	r.Header.Set("Nonce", "0123456789")
	r.Header.Set("Signature", "046843bc713753c26c897c73659fcd0482c568bb")
	got, err := recordRequest(r)
	require.NoError(t, err)
	_, err = verifySignature("nsfocus-waf-v3", got, map[string]any{"session_token": "fake-token", "session_sign_key": "fake-sign-key"})
	require.NoError(t, err)
}
