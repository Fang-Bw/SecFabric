package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type cloudSignatureVector struct {
	Name                       string
	Algorithm                  string
	RawBody                    string
	Host                       string
	Request                    RecordedRequest
	Secret                     map[string]any
	NonstandardRawKeySignature string
}

// These literals were independently calculated with Python hashlib/hmac and
// cross-checked with OpenSSL. The verifier and its helpers never sign fixtures.
// BCE uses the hex-ASCII signing key specified by bce-sdk-go v0.9.253, unlike
// the raw-key variant observed in the pinned OctoBus baiduwaf implementation.
func cloudSignatureVectors(t *testing.T) []cloudSignatureVector {
	t.Helper()
	var vectors []cloudSignatureVector
	require.NoError(t, json.Unmarshal([]byte(cloudSignatureGoldenJSON), &vectors))
	for i := range vectors {
		vectors[i].Request.RawBody = vectors[i].RawBody
		vectors[i].Request.Host = vectors[i].Host
		require.NoError(t, json.Unmarshal([]byte(vectors[i].RawBody), &vectors[i].Request.Body))
	}
	return vectors
}

func cloudRule(algorithm string) Rule {
	return Rule{ID: "cloud-signature", Type: "signature-recompute", Algorithm: algorithm, Reason: "Independently verify captured bytes and signing inputs"}
}

func TestCloudSignatureGoldenVectors(t *testing.T) {
	for _, vector := range cloudSignatureVectors(t) {
		t.Run(vector.Name, func(t *testing.T) {
			require.NoError(t, validateRule(cloudRule(vector.Algorithm)))
			fields, err := verifySignature(vector.Algorithm, vector.Request, vector.Secret)
			require.NoError(t, err)
			require.Contains(t, fields, "headers/authorization")
		})
	}
}

func TestCloudSignatureRecomputePreservesScopeAndOriginals(t *testing.T) {
	vectors := cloudSignatureVectors(t)
	for i := 0; i < len(vectors); i += 3 {
		base, reordered, scope := vectors[i], vectors[i+1], vectors[i+2]
		t.Run(base.Algorithm, func(t *testing.T) {
			left := Observation{Requests: []RecordedRequest{base.Request}}
			right := Observation{Requests: []RecordedRequest{reordered.Request}}
			beforeLeft, beforeRight := firstString(base.Request.Headers["authorization"]), firstString(reordered.Request.Headers["authorization"])
			a, b, proofs, err := recomputeSignatures(context.Background(), left, right, base.Secret, []Rule{cloudRule(base.Algorithm)})
			require.NoError(t, err)
			require.Len(t, proofs, 1)
			require.True(t, proofs[0].ReferenceValid)
			require.True(t, proofs[0].SFPValid)
			require.NotEqual(t, proofs[0].ReferenceBodySHA256, proofs[0].SFPBodySHA256)
			differences, err := compare(a, b, nil)
			require.NoError(t, err)
			require.Empty(t, differences)
			require.Equal(t, beforeLeft, firstString(base.Request.Headers["authorization"]))
			require.Equal(t, beforeRight, firstString(reordered.Request.Headers["authorization"]))
			a, b, _, err = recomputeSignatures(context.Background(), left, Observation{Requests: []RecordedRequest{scope.Request}}, base.Secret, []Rule{cloudRule(base.Algorithm)})
			require.NoError(t, err)
			differences, err = compare(a, b, nil)
			require.NoError(t, err)
			require.NotEmpty(t, differences, "valid signatures must not erase different service, region or expiration")
		})
	}
}

func TestCloudSignatureRejectsTampering(t *testing.T) {
	for i := 0; i < 9; i += 3 {
		for _, change := range []string{"signature", "identity", "key", "method", "path", "query", "content-type", "host", "timestamp", "duplicate-auth", "duplicate-signed-header", "missing-header", "scope", "unsupported-signed-headers"} {
			vector := cloudSignatureVectors(t)[i]
			t.Run(vector.Algorithm+"/"+change, func(t *testing.T) { assertCloudSignatureTamperingRejected(t, vector, change) })
		}
	}
}

func assertCloudSignatureTamperingRejected(t *testing.T, vector cloudSignatureVector, change string) {
	t.Helper()
	r := vector.Request
	switch change {
	case "signature":
		value := r.Headers["authorization"][0]
		replacement := "0"
		if strings.HasSuffix(value, replacement) {
			replacement = "1"
		}
		r.Headers["authorization"][0] = value[:len(value)-1] + replacement
	case "identity":
		r.Headers["authorization"][0] = strings.Replace(r.Headers["authorization"][0], "-id/", "-other-id/", 1)
	case "key":
		key := "secret_key"
		if vector.Algorithm == "volcengine-hmac-sha256" {
			key = "secret_access_key"
		}
		vector.Secret[key] = "fake-wrong-key"
	case "method":
		r.Method = "DELETE"
	case "path":
		r.Path += "/other"
	case "query":
		r.Query["Filter"] = []string{"changed"}
	case "content-type":
		r.Headers["content-type"] = []string{"text/plain"}
	case "host":
		r.Host = "other.example.test"
	case "timestamp":
		for _, h := range []string{"x-tc-timestamp", "x-date", "x-bce-date"} {
			if _, ok := r.Headers[h]; ok {
				r.Headers[h] = []string{"invalid-time"}
			}
		}
	case "duplicate-auth":
		r.Headers["authorization"] = append(r.Headers["authorization"], r.Headers["authorization"][0])
	case "duplicate-signed-header":
		r.Headers["content-type"] = []string{"application/json", "application/json"}
	case "missing-header":
		delete(r.Headers, "content-type")
	case "scope":
		r.Headers["authorization"][0] = strings.ReplaceAll(r.Headers["authorization"][0], "2026", "2025")
	case "unsupported-signed-headers":
		r.Headers["authorization"][0] = strings.Replace(r.Headers["authorization"][0], "content-type;host", "host", 1)
	}
	_, err := verifySignature(vector.Algorithm, r, vector.Secret)
	require.Error(t, err)
	for _, value := range vector.Secret {
		require.NotContains(t, err.Error(), value)
	}
}

func TestCloudSignatureTC3HeaderSetsRemainDistinct(t *testing.T) {
	vector := cloudSignatureVectors(t)[0]
	alternate := cloudSignatureVectors(t)[0].Request
	alternate.Headers["authorization"] = []string{"TC3-HMAC-SHA256 Credential=fake-tencent-id/2026-10-08/cfw/tc3_request, SignedHeaders=content-type;host, Signature=9505d3fd8301101f4e7016fc157bf6871e1038df0fa0d07b66e2c4ba73f5589d"}
	_, err := verifySignature(vector.Algorithm, alternate, vector.Secret)
	require.NoError(t, err)
	a, b, _, err := recomputeSignatures(context.Background(), Observation{Requests: []RecordedRequest{vector.Request}}, Observation{Requests: []RecordedRequest{alternate}}, vector.Secret, []Rule{cloudRule(vector.Algorithm)})
	require.NoError(t, err)
	differences, err := compare(a, b, nil)
	require.NoError(t, err)
	require.NotEmpty(t, differences, "signed header coverage cannot be erased")
}

func TestCloudSignatureKeepsUnsignedBusinessFields(t *testing.T) {
	for i := 0; i < 9; i += 3 {
		vector := cloudSignatureVectors(t)[i]
		alternate := cloudSignatureVectors(t)[i].Request
		alternate.Headers["x-business-scope"] = []string{"different"}
		a, b, _, err := recomputeSignatures(context.Background(), Observation{Requests: []RecordedRequest{vector.Request}}, Observation{Requests: []RecordedRequest{alternate}}, vector.Secret, []Rule{cloudRule(vector.Algorithm)})
		require.NoError(t, err)
		differences, err := compare(a, b, nil)
		require.NoError(t, err)
		require.NotEmpty(t, differences)
	}
}

func TestCloudSignatureBodyCoverage(t *testing.T) {
	for i := 0; i < 9; i += 3 {
		vector := cloudSignatureVectors(t)[i]
		t.Run(vector.Algorithm, func(t *testing.T) {
			changed := cloudSignatureVectors(t)[i].Request
			changed.RawBody = `{"a":9,"b":2}`
			_, err := verifySignature(vector.Algorithm, changed, vector.Secret)
			if vector.Algorithm == "baidu-bce-v1" {
				require.NoError(t, err, "BCE without a signed body digest authenticates no body bytes")
			} else {
				require.Error(t, err)
			}
			require.NoError(t, json.Unmarshal([]byte(changed.RawBody), &changed.Body))
			_, _, _, err = recomputeSignatures(context.Background(), Observation{Requests: []RecordedRequest{vector.Request}}, Observation{Requests: []RecordedRequest{changed}}, vector.Secret, []Rule{cloudRule(vector.Algorithm)})
			require.Error(t, err, "body semantics remain compared even when the signature excludes the body")
		})
	}
	vector := cloudSignatureVectors(t)[6]
	vector.Request.Headers["authorization"][0] = vector.Request.Headers["authorization"][0][:strings.LastIndex(vector.Request.Headers["authorization"][0], "/")+1] + vector.NonstandardRawKeySignature
	_, err := verifySignature(vector.Algorithm, vector.Request, vector.Secret)
	require.Error(t, err, "the pinned reference's raw HMAC key must not be accepted as standard BCE")
}

func TestCloudSignatureFixtureIdentityComesFromConfig(t *testing.T) {
	for i := 0; i < 9; i += 3 {
		vector := cloudSignatureVectors(t)[i]
		identity := "secret_id"
		if i == 3 {
			identity = "access_key_id"
		}
		if i == 6 {
			identity = "access_key"
		}
		id := vector.Secret[identity]
		delete(vector.Secret, identity)
		c := Case{SFP: SFPCall{Config: map[string]any{identity: id}, Secret: vector.Secret}}
		_, err := verifySignature(vector.Algorithm, vector.Request, signatureSecrets(c))
		require.NoError(t, err)
		c.SFP.Config[identity] = "fake-other-id"
		_, err = verifySignature(vector.Algorithm, vector.Request, signatureSecrets(c))
		require.Error(t, err)
	}
}

func TestCloudSignatureRejectsDifferentSignedHosts(t *testing.T) {
	signatures := []string{"TC3-HMAC-SHA256 Credential=fake-tencent-id/2026-10-08/cfw/tc3_request, SignedHeaders=content-type;host;x-tc-action, Signature=6f88fef4293523dac42034afd39f6783e17487f6b0f1a43d12b71229b8fdeb21", "HMAC-SHA256 Credential=fake-volcengine-id/20261008/cn-beijing/fw_center/request, SignedHeaders=content-type;host;x-content-sha256;x-date, Signature=a2deaee38a68678df69e3d2152e90b6963fed3f32a30c88f5f6cf237a7c77b7e", "bce-auth-v1/fake-bce-id/2026-10-08T01:02:03Z/1800/content-type;host;x-bce-date/168ea0d376cb242c5e05b0127be43096804b54291613b3f54a88eca6cfcc1978"}
	for n, authorization := range signatures {
		vector := cloudSignatureVectors(t)[n*3]
		t.Run(vector.Algorithm, func(t *testing.T) {
			alternate := cloudSignatureVectors(t)[n*3].Request
			alternate.Host = "other.example.test:10443"
			alternate.Headers["authorization"] = []string{authorization}
			_, err := verifySignature(vector.Algorithm, alternate, vector.Secret)
			require.NoError(t, err, "the alternate host signature is independently valid")
			_, _, _, err = recomputeSignatures(context.Background(), Observation{Requests: []RecordedRequest{vector.Request}}, Observation{Requests: []RecordedRequest{alternate}}, vector.Secret, []Rule{cloudRule(vector.Algorithm)})
			require.Error(t, err, "valid signatures on different hosts cannot prove request equivalence")
		})
	}
}

const cloudSignatureGoldenJSON = `[
  {
    "Name": "tencent-tc3-hmac-sha256/base",
    "Algorithm": "tencent-tc3-hmac-sha256",
    "RawBody": "{\"a\":1,\"b\":2}",
    "Host": "firewall.example.test:10443",
    "Secret": {
      "secret_id": "fake-tencent-id",
      "secret_key": "fake-tencent-key"
    },
    "Request": {
      "method": "POST",
      "path": "/v1/firewall/%E4%B8%AD",
      "query": {
        "Filter": [
          "a b/+"
        ],
        "Item": [
          "z",
          "a"
        ],
        "Empty": [
          ""
        ]
      },
      "headers": {
        "content-type": [
          "application/json"
        ],
        "x-tc-timestamp": [
          "1791421323"
        ],
        "x-tc-action": [
          "DescribeRules"
        ],
        "authorization": [
          "TC3-HMAC-SHA256 Credential=fake-tencent-id/2026-10-08/cfw/tc3_request, SignedHeaders=content-type;host;x-tc-action, Signature=7c90c81c5b7bed99ff48bf279fce19722bbd2274a6305d1eb5794e77b44c8a7b"
        ]
      }
    },
    "NonstandardRawKeySignature": ""
  },
  {
    "Name": "tencent-tc3-hmac-sha256/reordered",
    "Algorithm": "tencent-tc3-hmac-sha256",
    "RawBody": "{\"b\":2,\"a\":1}",
    "Host": "firewall.example.test:10443",
    "Secret": {
      "secret_id": "fake-tencent-id",
      "secret_key": "fake-tencent-key"
    },
    "Request": {
      "method": "POST",
      "path": "/v1/firewall/%E4%B8%AD",
      "query": {
        "Filter": [
          "a b/+"
        ],
        "Item": [
          "z",
          "a"
        ],
        "Empty": [
          ""
        ]
      },
      "headers": {
        "content-type": [
          "application/json"
        ],
        "x-tc-timestamp": [
          "1791421324"
        ],
        "x-tc-action": [
          "DescribeRules"
        ],
        "authorization": [
          "TC3-HMAC-SHA256 Credential=fake-tencent-id/2026-10-08/cfw/tc3_request, SignedHeaders=content-type;host;x-tc-action, Signature=2b23516f10758e4aafb763d134407755c890823f0bd14a704fe777ad5b3d7785"
        ]
      }
    },
    "NonstandardRawKeySignature": ""
  },
  {
    "Name": "tencent-tc3-hmac-sha256/scope",
    "Algorithm": "tencent-tc3-hmac-sha256",
    "RawBody": "{\"a\":1,\"b\":2}",
    "Host": "firewall.example.test:10443",
    "Secret": {
      "secret_id": "fake-tencent-id",
      "secret_key": "fake-tencent-key"
    },
    "Request": {
      "method": "POST",
      "path": "/v1/firewall/%E4%B8%AD",
      "query": {
        "Filter": [
          "a b/+"
        ],
        "Item": [
          "z",
          "a"
        ],
        "Empty": [
          ""
        ]
      },
      "headers": {
        "content-type": [
          "application/json"
        ],
        "x-tc-timestamp": [
          "1791421323"
        ],
        "x-tc-action": [
          "DescribeRules"
        ],
        "authorization": [
          "TC3-HMAC-SHA256 Credential=fake-tencent-id/2026-10-08/lighthouse/tc3_request, SignedHeaders=content-type;host;x-tc-action, Signature=5666cd861935279b9a69972af9843047d7eb387083a20bf0d5c2a5038a121e3c"
        ]
      }
    },
    "NonstandardRawKeySignature": ""
  },
  {
    "Name": "volcengine-hmac-sha256/base",
    "Algorithm": "volcengine-hmac-sha256",
    "RawBody": "{\"a\":1,\"b\":2}",
    "Host": "firewall.example.test:10443",
    "Secret": {
      "access_key_id": "fake-volcengine-id",
      "secret_access_key": "fake-volcengine-key"
    },
    "Request": {
      "method": "POST",
      "path": "/v1/firewall/%E4%B8%AD",
      "query": {
        "Filter": [
          "a b/+"
        ],
        "Item": [
          "z",
          "a"
        ],
        "Empty": [
          ""
        ]
      },
      "headers": {
        "content-type": [
          "application/json"
        ],
        "x-date": [
          "20261008T010203Z"
        ],
        "x-content-sha256": [
          "43258cff783fe7036d8a43033f830adfc60ec037382473548ac742b888292777"
        ],
        "authorization": [
          "HMAC-SHA256 Credential=fake-volcengine-id/20261008/cn-beijing/fw_center/request, SignedHeaders=content-type;host;x-content-sha256;x-date, Signature=9f1ab92c0a6e9001b745da3531a64743847f1e2160d0900c9b62149be69dbd59"
        ]
      }
    },
    "NonstandardRawKeySignature": ""
  },
  {
    "Name": "volcengine-hmac-sha256/reordered",
    "Algorithm": "volcengine-hmac-sha256",
    "RawBody": "{\"b\":2,\"a\":1}",
    "Host": "firewall.example.test:10443",
    "Secret": {
      "access_key_id": "fake-volcengine-id",
      "secret_access_key": "fake-volcengine-key"
    },
    "Request": {
      "method": "POST",
      "path": "/v1/firewall/%E4%B8%AD",
      "query": {
        "Filter": [
          "a b/+"
        ],
        "Item": [
          "z",
          "a"
        ],
        "Empty": [
          ""
        ]
      },
      "headers": {
        "content-type": [
          "application/json"
        ],
        "x-date": [
          "20261008T010204Z"
        ],
        "x-content-sha256": [
          "3fb75453225c732a76b7899ea2096dda1455189c89817239732182f73fe5a09f"
        ],
        "authorization": [
          "HMAC-SHA256 Credential=fake-volcengine-id/20261008/cn-beijing/fw_center/request, SignedHeaders=content-type;host;x-content-sha256;x-date, Signature=b9ebc2fb2eefd2005bc66d802d98dabcd78c9abb989c87baa6056b277e0df94b"
        ]
      }
    },
    "NonstandardRawKeySignature": ""
  },
  {
    "Name": "volcengine-hmac-sha256/scope",
    "Algorithm": "volcengine-hmac-sha256",
    "RawBody": "{\"a\":1,\"b\":2}",
    "Host": "firewall.example.test:10443",
    "Secret": {
      "access_key_id": "fake-volcengine-id",
      "secret_access_key": "fake-volcengine-key"
    },
    "Request": {
      "method": "POST",
      "path": "/v1/firewall/%E4%B8%AD",
      "query": {
        "Filter": [
          "a b/+"
        ],
        "Item": [
          "z",
          "a"
        ],
        "Empty": [
          ""
        ]
      },
      "headers": {
        "content-type": [
          "application/json"
        ],
        "x-date": [
          "20261008T010203Z"
        ],
        "x-content-sha256": [
          "43258cff783fe7036d8a43033f830adfc60ec037382473548ac742b888292777"
        ],
        "authorization": [
          "HMAC-SHA256 Credential=fake-volcengine-id/20261008/cn-shanghai/fw_center/request, SignedHeaders=content-type;host;x-content-sha256;x-date, Signature=28fb20a0d60794957cb6536ea98c6e2e25dd49d55b82d76f7648b0553e543466"
        ]
      }
    },
    "NonstandardRawKeySignature": ""
  },
  {
    "Name": "baidu-bce-v1/base",
    "Algorithm": "baidu-bce-v1",
    "RawBody": "{\"a\":1,\"b\":2}",
    "Host": "firewall.example.test:10443",
    "Secret": {
      "access_key": "fake-bce-id",
      "secret_key": "fake-bce-key"
    },
    "Request": {
      "method": "POST",
      "path": "/v1/firewall/%E4%B8%AD",
      "query": {
        "Filter": [
          "a b/+"
        ],
        "Item": [
          "z",
          "a"
        ],
        "Empty": [
          ""
        ]
      },
      "headers": {
        "content-type": [
          "application/json"
        ],
        "x-bce-date": [
          "2026-10-08T01:02:03Z"
        ],
        "authorization": [
          "bce-auth-v1/fake-bce-id/2026-10-08T01:02:03Z/1800/content-type;host;x-bce-date/cb8015b2f3e14bf0d3065d12c73615139269bf1ede15986f192b6bd407433438"
        ]
      }
    },
    "NonstandardRawKeySignature": "a3383ec0ae15bbdc607da34f42f7d2287f43ed303e5c375b3c3e2240cd8d3fb6"
  },
  {
    "Name": "baidu-bce-v1/reordered",
    "Algorithm": "baidu-bce-v1",
    "RawBody": "{\"b\":2,\"a\":1}",
    "Host": "firewall.example.test:10443",
    "Secret": {
      "access_key": "fake-bce-id",
      "secret_key": "fake-bce-key"
    },
    "Request": {
      "method": "POST",
      "path": "/v1/firewall/%E4%B8%AD",
      "query": {
        "Filter": [
          "a b/+"
        ],
        "Item": [
          "z",
          "a"
        ],
        "Empty": [
          ""
        ]
      },
      "headers": {
        "content-type": [
          "application/json"
        ],
        "x-bce-date": [
          "2026-10-08T01:02:04Z"
        ],
        "authorization": [
          "bce-auth-v1/fake-bce-id/2026-10-08T01:02:04Z/1800/content-type;host;x-bce-date/01859b9d9aa5ea3669d0f03eb32a8941de27211c3bbf9a86a84ab10ee5b7ca4e"
        ]
      }
    },
    "NonstandardRawKeySignature": ""
  },
  {
    "Name": "baidu-bce-v1/scope",
    "Algorithm": "baidu-bce-v1",
    "RawBody": "{\"a\":1,\"b\":2}",
    "Host": "firewall.example.test:10443",
    "Secret": {
      "access_key": "fake-bce-id",
      "secret_key": "fake-bce-key"
    },
    "Request": {
      "method": "POST",
      "path": "/v1/firewall/%E4%B8%AD",
      "query": {
        "Filter": [
          "a b/+"
        ],
        "Item": [
          "z",
          "a"
        ],
        "Empty": [
          ""
        ]
      },
      "headers": {
        "content-type": [
          "application/json"
        ],
        "x-bce-date": [
          "2026-10-08T01:02:03Z"
        ],
        "authorization": [
          "bce-auth-v1/fake-bce-id/2026-10-08T01:02:03Z/3600/content-type;host;x-bce-date/5f85ae500cf69bd9aa0fd7b06ab0e5df1ace4fc657276c4fbfbc3d8207bc625a"
        ]
      }
    },
    "NonstandardRawKeySignature": ""
  }
]`
