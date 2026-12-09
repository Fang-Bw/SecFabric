package executor

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func testEncryptOpenSSL(t *testing.T, key, iv, prefix, plaintext []byte, padding string) []byte {
	t.Helper()
	k := fitBytes(key, 32)
	v := fitBytes(iv, aes.BlockSize)
	block, err := aes.NewCipher(k)
	require.NoError(t, err)
	var padded []byte
	if padding == "zero" {
		rem := len(plaintext) % aes.BlockSize
		padded = append([]byte(nil), plaintext...)
		if rem != 0 {
			padded = append(padded, bytes.Repeat([]byte{0}, aes.BlockSize-rem)...)
		}
	} else {
		pad := aes.BlockSize - len(plaintext)%aes.BlockSize
		padded = append(append([]byte(nil), plaintext...), bytes.Repeat([]byte{byte(pad)}, pad)...)
	}
	encrypted := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, v).CryptBlocks(encrypted, padded)
	return append(append([]byte(nil), prefix...), encrypted...)
}

func TestResponseDecryptOpenSSLFieldAndPagination(t *testing.T) {
	secretKey := "fake-epp-secret-longer-than-thirty-two-bytes-for-openssl-compat=="
	secretIV := "a1q86422V5" // 10-byte IV like EPP OpenAPI docs
	prefix := []byte("tv%D")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		pageIndex := r.Form.Get("page_index")
		var payload map[string]any
		switch pageIndex {
		case "0":
			payload = map[string]any{
				"list":  []map[string]any{{"computername": "HOST-01", "echo_secret": secretKey}},
				"total": 2,
			}
		case "1":
			payload = map[string]any{
				"list":  []map[string]any{{"computername": "HOST-02"}},
				"total": 2,
			}
		default:
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{"errno": 1, "data": nil, "errmsg": "bad page"})
			return
		}
		plain, err := json.Marshal(payload)
		require.NoError(t, err)
		cipherBytes := testEncryptOpenSSL(t, []byte(secretKey), []byte(secretIV), prefix, plain, "pkcs7")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"errno":  0,
			"data":   base64.StdEncoding.EncodeToString(cipherBytes),
			"errmsg": "success",
		})
	}))
	defer server.Close()

	pkg := &pkgspec.Package{
		Connector: pkgspec.Connector{
			Transport: "http",
			HTTP:      pkgspec.HTTP{BaseURL: "${config.base_url}"},
			Auth:      pkgspec.Auth{Type: "none"},
		},
		Operations: []pkgspec.Operation{
			{
				ID:    "hosts.list",
				Kind:  "readonly",
				Risk:  "L0",
				Input: pkgspec.Schema{"type": "object", "properties": map[string]any{"page": map[string]any{"type": "integer"}, "page_size": map[string]any{"type": "integer"}}},
				Request: pkgspec.Request{
					Method:   "POST",
					Path:     "/openapi/statistics/pcinfolist",
					Encoding: "form",
					Body: map[string]any{
						"page_index": "${string(input.page - 1)}",
						"page_size":  "${string(input.page_size)}",
					},
				},
				Pagination: &pkgspec.Pagination{
					Type:       "page",
					In:         "body",
					PageParam:  "page",
					LimitParam: "page_size",
					StartPage:  1,
					PageSize:   1,
					MaxPages:   5,
				},
				Response: pkgspec.Response{
					Success: "resp.status == 200 && resp.body.errno == 0",
					Error:   map[string]string{"message": "string(default(resp.body.errmsg, 'failed'))"},
					Decrypt: &pkgspec.ResponseDecrypt{
						Field:            "data",
						Encoding:         "base64",
						StripPrefixBytes: 4,
						Algorithm:        "aes-256-cbc",
						Key:              "${secret.app_secret}",
						IV:               "${secret.iv}",
						KeyMode:          "openssl",
						Padding:          "pkcs7",
						OutputFormat:     "json",
					},
					Data:  "resp.body.data",
					Items: "resp.body.data.list",
					Total: "resp.body.data.total",
				},
			},
		},
	}

	exec := New(Options{})
	defer exec.Close()
	res, err := exec.Invoke(context.Background(), Device{
		ID:         "epp-1",
		Config:     map[string]any{"base_url": server.URL},
		Secret:     map[string]any{"app_secret": secretKey, "iv": secretIV},
		PackageRef: pkg,
	}, "hosts.list", map[string]any{})
	require.NoError(t, err)
	require.Equal(t, 2, res.Pages)
	require.Equal(t, int64(2), res.Total)
	require.Len(t, res.Items, 2)
	require.True(t, res.Redacted)
	first := res.Items[0].(map[string]any)
	require.Equal(t, "HOST-01", first["computername"])
	require.NotContains(t, first["echo_secret"], secretKey)
}

func TestResponseDecryptErrorEnvelopeAndStrictKeyFailureDoNotLeakSecrets(t *testing.T) {
	secretKey := "short-secret-value"
	secretIV := "short-iv"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/fail" {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"errno": 1, "data": nil, "errmsg": "token expired"})
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		cipherBytes := testEncryptOpenSSL(t, []byte(secretKey), []byte(secretIV), nil, []byte(`{"ok":true}`), "zero")
		_, _ = w.Write([]byte(hex.EncodeToString(cipherBytes)))
	}))
	defer server.Close()

	pkg := &pkgspec.Package{
		Connector: pkgspec.Connector{
			Transport: "http",
			HTTP:      pkgspec.HTTP{BaseURL: "${config.base_url}"},
			Auth:      pkgspec.Auth{Type: "none"},
		},
		Operations: []pkgspec.Operation{
			{
				ID:    "op.fail",
				Kind:  "readonly",
				Risk:  "L0",
				Input: pkgspec.Schema{"type": "object"},
				Request: pkgspec.Request{
					Method: "GET",
					Path:   "/fail",
				},
				Response: pkgspec.Response{
					Success: "resp.status == 200 && resp.body.errno == 0",
					Error:   map[string]string{"message": "string(resp.body.errmsg)"},
					Decrypt: &pkgspec.ResponseDecrypt{
						Field:     "data",
						Algorithm: "aes-256-cbc",
						Key:       "${secret.app_secret}",
						IV:        "${secret.iv}",
						KeyMode:   "openssl",
					},
					Data: "resp.body.data",
				},
			},
			{
				ID:    "op.strict",
				Kind:  "readonly",
				Risk:  "L0",
				Input: pkgspec.Schema{"type": "object"},
				Request: pkgspec.Request{
					Method: "GET",
					Path:   "/raw",
				},
				Response: pkgspec.Response{
					Success: "resp.status == 200",
					Decrypt: &pkgspec.ResponseDecrypt{
						Encoding:     "hex",
						Algorithm:    "aes-256-cbc",
						Key:          "${secret.app_secret}",
						IV:           "${secret.iv}",
						KeyMode:      "strict",
						Padding:      "zero",
						OutputFormat: "text",
					},
					Data: "resp.body",
				},
			},
			{
				ID:    "op.hex.zero.text",
				Kind:  "readonly",
				Risk:  "L0",
				Input: pkgspec.Schema{"type": "object"},
				Request: pkgspec.Request{
					Method: "GET",
					Path:   "/raw",
				},
				Response: pkgspec.Response{
					Success: "resp.status == 200",
					Decrypt: &pkgspec.ResponseDecrypt{
						Encoding:     "hex",
						Algorithm:    "aes-256-cbc",
						Key:          "${secret.app_secret}",
						IV:           "${secret.iv}",
						KeyMode:      "openssl",
						Padding:      "zero",
						OutputFormat: "text",
					},
					Data: "resp.body",
				},
			},
		},
	}

	exec := New(Options{})
	defer exec.Close()
	dev := Device{
		ID:         "epp-2",
		Config:     map[string]any{"base_url": server.URL},
		Secret:     map[string]any{"app_secret": secretKey, "iv": secretIV},
		PackageRef: pkg,
	}

	_, err := exec.Invoke(context.Background(), dev, "op.fail", nil)
	require.Error(t, err)
	require.ErrorContains(t, err, "token expired")

	_, err = exec.Invoke(context.Background(), dev, "op.strict", nil)
	require.Error(t, err)
	require.ErrorContains(t, err, "SF_UPSTREAM_PROTOCOL")
	require.NotContains(t, err.Error(), secretKey)
	require.NotContains(t, err.Error(), secretIV)

	res, err := exec.Invoke(context.Background(), dev, "op.hex.zero.text", nil)
	require.NoError(t, err)
	require.Equal(t, `{"ok":true}`, res.Data)
}
