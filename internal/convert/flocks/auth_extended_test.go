package flocks

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"hash"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

type upstreamAuthVectors struct {
	Huawei []struct {
		Name, AK, SK, Method, Host, Path, Query, BodyText string
		QueryInput                                        map[string]any
		Headers                                           map[string]string
	}
	RSA struct {
		Parameters []rsaOAEPParameters
		SourceIDs  []string
	}
	ATrust []struct {
		Name, AppID, AppSecret, Path, BodyText string
		Query                                  map[string]any
		Headers                                map[string]string
	}
}

type rsaOAEPParameters struct {
	Hash, MGF1Hash string
	Label          []byte
}

func loadUpstreamAuthVectors(t *testing.T) upstreamAuthVectors {
	t.Helper()
	data, err := os.ReadFile("../../../testdata/flocks-auth-vectors.json")
	require.NoError(t, err)
	var result upstreamAuthVectors
	require.NoError(t, json.Unmarshal(data, &result))
	return result
}

func TestATrustConvertedAuthenticationMatchesUpstreamWireVectors(t *testing.T) {
	p := convertedAuthPackage(t, "sangfor_atrust_v3")
	operation := authOperation(t, p, "POST", "/api/v3/user/create")
	for _, vector := range loadUpstreamAuthVectors(t).ATrust {
		t.Run(vector.Name, func(t *testing.T) {
			requests := make(chan authWireRequest, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				requests <- authWireRequest{r.Method, r.URL.EscapedPath(), r.URL.Query(), r.Header.Clone(), string(body), err}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"code":0,"accepted":true}`))
			}))
			t.Cleanup(server.Close)
			var body any
			require.NoError(t, json.Unmarshal([]byte(vector.BodyText), &body))
			device := executor.Device{ID: vector.Name, PackageRef: p,
				Config: map[string]any{"base_url": server.URL, "tls_verify": true},
				Secret: map[string]any{"app_id": vector.AppID, "app_secret": vector.AppSecret}}
			_, err := authExecutor(t).Invoke(context.Background(), device, operation, map[string]any{"body": body, "query": vector.Query})
			require.NoError(t, err)
			wire := <-requests
			require.NoError(t, wire.err)
			require.Equal(t, vector.Path, wire.path)
			require.Equal(t, vector.BodyText, wire.body)
			require.Equal(t, "locale=zh-cn", wire.headers.Get("Cookie"))
			for name, expected := range vector.Headers {
				require.Equal(t, expected, wire.headers.Get(name), name)
			}
		})
	}
}

func TestHuaweiConvertedAuthenticationMatchesUpstreamWireVectors(t *testing.T) {
	p := convertedAuthPackage(t, "huaweicloud_waf_v39")
	require.Equal(t, "sign", p.Connector.Auth.Type)
	for _, vector := range loadUpstreamAuthVectors(t).Huawei {
		t.Run(vector.Name, func(t *testing.T) {
			request := make(chan authWireRequest, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				request <- authWireRequest{r.Method, r.URL.EscapedPath(), r.URL.Query(), r.Header.Clone(), string(body), err}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"accepted":true}`))
			}))
			t.Cleanup(server.Close)
			// Keep the vector's fixed HTTP authority while dialing only the local fixture.
			original := http.DefaultTransport
			transport := original.(*http.Transport).Clone()
			transport.Proxy = nil
			transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
			}
			http.DefaultTransport = transport
			t.Cleanup(func() { http.DefaultTransport = original; transport.CloseIdleConnections() })
			copy := *p
			copy.Operations = append([]pkgspec.Operation(nil), p.Operations...)
			operation := authOperation(t, p, "POST", "/v1/${input.project_id}/waf/instance")
			for i := range copy.Operations {
				if copy.Operations[i].ID != operation {
					continue
				}
				// Extra synthetic paths exercise the converted signing declaration's
				// trailing-slash/root boundaries; no vendor route is claimed for them.
				copy.Operations[i].Request.Path = vector.Path
				copy.Operations[i].Request.Query = map[string]any{"$expr": "input.query"}
				copy.Operations[i].Request.Headers = map[string]any{"X-Fixture-Unsigned": "Unicode 测试"}
			}
			input := map[string]any{"project_id": "fake-project", "query": vector.QueryInput}
			if vector.BodyText != "" {
				var body any
				require.NoError(t, json.Unmarshal([]byte(vector.BodyText), &body))
				input["body"] = body
			}
			_, err := authExecutor(t).Invoke(context.Background(), executor.Device{ID: vector.Name, PackageRef: &copy,
				Config: map[string]any{"base_url": "http://" + vector.Host, "tls_verify": true},
				Secret: map[string]any{"ak": vector.AK, "sk": vector.SK}}, operation, input)
			require.NoError(t, err)
			wire := <-request
			require.NoError(t, wire.err)
			require.Equal(t, vector.Method, wire.method)
			require.Equal(t, vector.Path, wire.path)
			require.Equal(t, vector.Query, wire.query.Encode())
			require.Equal(t, vector.BodyText, wire.body)
			for name, expected := range vector.Headers {
				require.Equal(t, expected, wire.headers.Get(name), name)
			}
		})
	}
}

func TestOneSIGConvertedLoginDecryptsAndRepeatsPreflightOnExpiry(t *testing.T) {
	vectors := loadUpstreamAuthVectors(t)
	const plaintext = "fake-password-测试-only"
	require.Equal(t, []string{"onesig", "onesigLegacy"}, vectors.RSA.SourceIDs)
	parameters := make(map[string]rsaOAEPParameters)
	for _, p := range vectors.RSA.Parameters {
		require.Equal(t, p.Hash, p.MGF1Hash)
		require.Nil(t, p.Label)
		parameters[p.Hash] = p
	}
	require.Len(t, parameters, 2)
	for _, test := range []struct {
		version, algorithm string
		status, code       int
	}{
		{"20260321", "sha256", 401, 0}, {"20260321", "sha1", 403, 0},
		{"20250710", "sha256", 200, 1019}, {"20260321", "sha256", 200, 1020},
		{"20260321", "sha256", 200, 1021}, {"20260321", "sha256", 200, 1022},
	} {
		t.Run(fmt.Sprintf("%s-%s-%d-%d", test.version, test.algorithm, test.status, test.code), func(t *testing.T) {
			privateKey, publicKey := generateOneSIGTestKeyPair(t)
			require.Contains(t, parameters, test.algorithm)
			p := convertedAuthPackage(t, "onesig_v2_5_3_D"+test.version)
			require.Equal(t, "session", p.Connector.Auth.Type)
			operation := authOperation(t, p, "GET", "/v3/account")
			var calls []string
			var passwords []string
			var wireErrors []error
			var wireMu sync.Mutex
			logins, accounts := 0, 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				wireMu.Lock()
				defer wireMu.Unlock()
				calls = append(calls, r.Method+" "+r.URL.Path)
				if r.URL.Query().Get("lang") != "zh" {
					wireErrors = append(wireErrors, fmt.Errorf("missing lang=zh on %s", r.URL.Path))
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/api/v3/captcha":
					w.Header().Add("Set-Cookie", "preflight=fake-before; Path=/; HttpOnly")
					_, _ = w.Write([]byte(`{"responseCode":0,"data":{"enableCaptcha":false,"enableTotp":false}}`))
				case "/api/v3/pubkey":
					if !strings.Contains(r.Header.Get("Cookie"), "preflight=fake-before") {
						wireErrors = append(wireErrors, fmt.Errorf("pubkey lost before cookie"))
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"responseCode": 0, "data": map[string]any{"pubkey": publicKey}})
				case "/api/v3/login":
					logins++
					var body map[string]string
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						wireErrors = append(wireErrors, err)
					}
					if body["username"] != "fake-user" {
						wireErrors = append(wireErrors, fmt.Errorf("unexpected username"))
					}
					password := body["password"]
					if test.version == "20260321" {
						var err error
						password, err = decryptOneSIGPassword(privateKey, password, parameters[test.algorithm])
						if err != nil {
							wireErrors = append(wireErrors, err)
						}
					}
					passwords = append(passwords, password)
					w.Header().Add("Set-Cookie", fmt.Sprintf("session=fake-session-%d; Path=/; HttpOnly", logins))
					_, _ = w.Write([]byte(`{"responseCode":0,"data":{}}`))
				case "/api/v3/account":
					accounts++
					if !strings.Contains(r.Header.Get("Cookie"), fmt.Sprintf("session=fake-session-%d", logins)) {
						wireErrors = append(wireErrors, fmt.Errorf("account lost current session cookie"))
					}
					if accounts == 1 {
						w.WriteHeader(test.status)
						_, _ = fmt.Fprintf(w, `{"responseCode":%d}`, test.code)
						return
					}
					_, _ = w.Write([]byte(`{"responseCode":0,"data":{"accepted":true}}`))
				default:
					w.WriteHeader(404)
				}
			}))
			t.Cleanup(server.Close)
			device := executor.Device{ID: t.Name(), PackageRef: p, Config: map[string]any{"base_url": server.URL, "api_prefix": "/api", "username": "fake-user", "oaep_hash": test.algorithm, "tls_verify": true}, Secret: map[string]any{"password": plaintext}}
			_, err := authExecutor(t).Invoke(context.Background(), device, operation, map[string]any{})
			require.NoError(t, err)
			wireMu.Lock()
			defer wireMu.Unlock()
			require.Empty(t, wireErrors)
			require.Equal(t, []string{plaintext, plaintext}, passwords)
			cycle := []string{"GET /api/v3/captcha", "GET /api/v3/pubkey", "POST /api/v3/login", "GET /api/v3/account"}
			if test.version == "20250710" {
				cycle = []string{"GET /api/v3/captcha", "POST /api/v3/login", "GET /api/v3/account"}
			}
			require.Equal(t, append(append([]string{}, cycle...), cycle...), calls)
		})
	}
}

func generateOneSIGTestKeyPair(t *testing.T) (*rsa.PrivateKey, string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	publicDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	require.NoError(t, err)
	return key, string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicDER}))
}

func decryptOneSIGPassword(key *rsa.PrivateKey, encrypted string, parameters rsaOAEPParameters) (string, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		return "", err
	}
	var digest hash.Hash
	switch parameters.Hash {
	case "sha1":
		digest = sha1.New()
	case "sha256":
		digest = sha256.New()
	default:
		return "", fmt.Errorf("unsupported reference OAEP hash %q", parameters.Hash)
	}
	plaintext, err := rsa.DecryptOAEP(digest, nil, key, ciphertext, parameters.Label)
	return string(plaintext), err
}
