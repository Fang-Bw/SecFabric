package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// Independently calculated using Python's hashlib/hmac, from protocol facts at
// octobus@fe5f59b:services/ctyun__accessone#QueryDomainList. All inputs are synthetic.
//
//go:embed testdata/eop-vectors.json
var eopVectorsJSON []byte

func eopVectors(t *testing.T) []cloudSignatureVector {
	t.Helper()
	var vectors []cloudSignatureVector
	require.NoError(t, json.Unmarshal(eopVectorsJSON, &vectors))
	for i := range vectors {
		vectors[i].Request.RawBody = vectors[i].RawBody
		if vectors[i].RawBody != "" {
			require.NoError(t, json.Unmarshal([]byte(vectors[i].RawBody), &vectors[i].Request.Body))
		}
	}
	return vectors
}

func TestR13iEOPGoldenAndProof(t *testing.T) {
	rule := cloudRule("ctyun-eop-hmac-sha256")
	require.NoError(t, validateRule(rule))
	vectors := eopVectors(t)
	for _, v := range vectors {
		fields, err := verifySignature(rule.Algorithm, v.Request, v.Secret)
		require.NoError(t, err)
		require.Equal(t, []string{"headers/eop-authorization", "headers/eop-date", "headers/ctyun-eop-request-id"}, fields)
	}
	left, right := Observation{Requests: []RecordedRequest{vectors[0].Request}}, Observation{Requests: []RecordedRequest{vectors[1].Request}}
	a, b, proofs, err := recomputeSignatures(context.Background(), left, right, vectors[0].Secret, []Rule{rule})
	require.NoError(t, err)
	require.Len(t, proofs, 1)
	require.NotEqual(t, proofs[0].ReferenceBodySHA256, proofs[0].SFPBodySHA256)
	diffs, err := compare(a, b, nil)
	require.NoError(t, err)
	require.Empty(t, diffs)
	require.Equal(t, "fake-request-id-one", firstString(left.Requests[0].Headers["ctyun-eop-request-id"]))
	// A verified signature does not make reordered query values or ordinary
	// header changes equivalent, even though EOP sorts values while signing.
	changed := eopVectors(t)[1].Request
	changed.Query["tag"] = []string{"/", "a b", "a b"}
	changed.Headers["x-business"] = []string{"changed"}
	a, b, _, err = recomputeSignatures(context.Background(), left, Observation{Requests: []RecordedRequest{changed}}, vectors[0].Secret, []Rule{rule})
	require.NoError(t, err)
	diffs, err = compare(a, b, nil)
	require.NoError(t, err)
	require.NotEmpty(t, diffs)
	// EOP does not sign the method or path: the pairing guard must retain both.
	for _, field := range []string{"method", "path", "body"} {
		changed := eopVectors(t)[1].Request
		switch field {
		case "method":
			changed.Method = "DELETE"
		case "path":
			changed.Path = "/different"
		case "body":
			changed.Body = map[string]any{"different": true}
		}
		_, _, _, err := recomputeSignatures(context.Background(), left, Observation{Requests: []RecordedRequest{changed}}, vectors[0].Secret, []Rule{rule})
		require.Error(t, err)
	}
}

func TestR13iEOPRejectsTampering(t *testing.T) {
	for _, field := range []string{"eop-authorization", "eop-date", "ctyun-eop-request-id", "body", "query", "ak", "sk", "duplicate", "missing"} {
		t.Run(field, func(t *testing.T) {
			v := eopVectors(t)[0]
			switch field {
			case "body":
				v.Request.RawBody += " "
			case "query":
				v.Request.Query["extra"] = []string{"changed"}
			case "ak", "sk":
				v.Secret[field] = "fake-wrong"
			case "duplicate":
				v.Request.Headers["eop-date"] = append(v.Request.Headers["eop-date"], "20261008T010203Z")
			case "missing":
				delete(v.Request.Headers, "ctyun-eop-request-id")
			default:
				v.Request.Headers[field][0] += "changed"
			}
			_, err := verifySignature("ctyun-eop-hmac-sha256", v.Request, v.Secret)
			require.Error(t, err)
			require.NotContains(t, err.Error(), "fake-eop-sk")
		})
	}
}
