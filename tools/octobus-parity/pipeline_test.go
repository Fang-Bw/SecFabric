package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/testutil/packagehistory"
	"github.com/stretchr/testify/require"
)

func TestPipelineRunsConnectRecorderAndRealExecutor(t *testing.T) {
	for _, wrong := range []bool{false, true} {
		t.Run(map[bool]string{false: "equal", true: "request-and-output-difference"}[wrong], func(t *testing.T) {
			c := Case{Name: "independent-pipeline-fixture", SFP: SFPCall{Operation: "objects.list", Input: map[string]any{}}, Upstream: []Route{{Method: "GET", Path: "/objects", Status: 200, Body: map[string]any{"items": []any{map[string]any{"id": "case-1"}}}}}}
			c.Reference.Method = "independent.Service/List"
			p := &pkgspec.Package{Connector: pkgspec.Connector{HTTP: pkgspec.HTTP{BaseURL: "${config.base_url}"}, Auth: pkgspec.Auth{Type: "none"}}, Operations: []pkgspec.Operation{{ID: "objects.list", Kind: "readonly", Request: pkgspec.Request{Method: "GET", Path: "/objects", Query: map[string]any{"count": 2}}, Response: pkgspec.Response{Data: "resp.body"}}}}
			invoke := func(ctx context.Context, upstream string) (any, error) {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					require.Equal(t, "/independent.Service/List", r.URL.Path)
					require.Equal(t, "application/json", r.Header.Get("Content-Type"))
					count := "2"
					if wrong {
						count = "3"
					}
					response, err := http.Get(upstream + "/objects?count=" + count)
					require.NoError(t, err)
					defer response.Body.Close()
					var data any
					require.NoError(t, json.NewDecoder(response.Body).Decode(&data))
					if wrong {
						data.(map[string]any)["extra"] = true
					}
					w.Header().Set("Content-Type", "application/json")
					require.NoError(t, json.NewEncoder(w).Encode(data))
				}))
				defer server.Close()
				return callConnect(ctx, server.URL+"/"+c.Reference.Method, map[string]any{})
			}
			result := runCase(context.Background(), p, c, invoke)
			require.Empty(t, result.Error)
			if wrong {
				require.Equal(t, "different", result.Status)
				require.Len(t, result.Differences, 2)
			} else {
				require.Equal(t, "passed", result.Status)
				require.Empty(t, result.Differences)
			}
			require.NotNil(t, result.Reference)
			require.NotNil(t, result.SFP)
		})
	}
}

func TestConnectRejectsNonLoopbackReservedPortsAndRedirects(t *testing.T) {
	for _, address := range []string{"http://127.0.0.1:8080/path", "http://127.0.0.1:8081/path", "http://192.0.2.1:12000/path", "https://example.invalid/path"} {
		_, err := callConnect(context.Background(), address, map[string]any{})
		require.ErrorContains(t, err, "loopback")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "http://127.0.0.1:8080")
		w.WriteHeader(302)
	}))
	defer server.Close()
	_, err := callConnect(context.Background(), server.URL, map[string]any{})
	require.Error(t, err)
}

func TestRecorderCanonicalizesJSONAndPreservesSemanticHeaders(t *testing.T) {
	r := httptest.NewRequest("POST", "http://127.0.0.1/objects?z=3&a=1&a=2", strings.NewReader(`{"b":2,"a":1}`))
	r.Header.Set("X-Signature", "fake-signature")
	r.Header.Set("User-Agent", "arbitrary-runtime")
	r.Header.Set("Accept", "application/json")
	recorded, err := recordRequest(r)
	require.NoError(t, err)
	require.Equal(t, []string{"1", "2"}, recorded.Query["a"])
	require.Equal(t, []string{"fake-signature"}, recorded.Headers["x-signature"])
	require.Equal(t, []string{"arbitrary-runtime"}, recorded.Headers["user-agent"])
	require.Equal(t, map[string]any{"a": json.Number("1"), "b": json.Number("2")}, recorded.Body)
}

func TestJSONNormalizationKeepsLargeIntegerDifferences(t *testing.T) {
	left, err := jsonValue(map[string]any{"output": json.RawMessage(`{"id":9007199254740992}`)})
	require.NoError(t, err)
	right, err := jsonValue(map[string]any{"output": json.RawMessage(`{"id":9007199254740993}`)})
	require.NoError(t, err)
	differences, err := compare(left, right, nil)
	require.NoError(t, err)
	require.Len(t, differences, 1)
	left, err = jsonValue(json.RawMessage(`{"output":{"count":1}}`))
	require.NoError(t, err)
	right, err = jsonValue(json.RawMessage(`{"output":{"count":1.0}}`))
	require.NoError(t, err)
	differences, err = compare(left, right, nil)
	require.NoError(t, err)
	require.Empty(t, differences)
}

func TestAuthoredPackageFixturesExerciseExistingSFPOperations(t *testing.T) {
	for _, directory := range []string{
		"waf/chaitin-safeline-v1-0-0",
		"firewall/sangfor-af-v8-0-85", "firewall/sangfor-af-v8-0-48",
		"firewall/qianxin-secgate3600-v3-6-6-0", "edr/huorong-edr-v1-0",
		"identity/sangfor-atrust-v3",
		"firewall/threatbook-onesig-v2-5-3-20250710", "firewall/threatbook-onesig-v2-5-3-20260321",
	} {
		t.Run(directory, func(t *testing.T) {
			root := filepath.Join("..", "..", "packages", directory)
			cases, err := loadCases(root)
			require.NoError(t, err)
			p, validation := pkgspec.Load(root)
			require.Empty(t, validation.Errors)
			if directory == "identity/sangfor-atrust-v3" {
				// These parity fixtures record the pre-manual-review contract.
				// R19b's current wire contract is covered by TestR19bManualContracts;
				// historical evidence must run against its matching release.
				p, validation = pkgspec.FromFiles(packagehistory.Files(t, directory))
				require.Empty(t, validation.Errors)
				require.Equal(t, "1.0.8", p.Metadata.Version)
			}
			for _, c := range cases {
				t.Run(c.Name, func(t *testing.T) {
					if c.ReferenceUnavailable != "" {
						_, exists := p.Operation(c.SFP.Operation)
						require.True(t, exists)
						result := runCase(context.Background(), p, c, nil)
						require.Equal(t, "unavailable", result.Status)
						require.False(t, result.SemanticEqual)
						return
					}
					recorder := &upstreamRecorder{routes: c.Upstream}
					server := httptest.NewServer(recorder)
					defer server.Close()
					engine := executor.New(executor.Options{})
					defer engine.Close()
					config := copyMap(c.SFP.Config)
					config["base_url"] = server.URL
					_, err := engine.Invoke(context.Background(), executor.Device{ID: "fixture-check", PackageRef: p, Config: config, Secret: c.SFP.Secret}, c.SFP.Operation, c.SFP.Input)
					require.NoError(t, err)
					require.NotEmpty(t, recorder.observe(nil).Requests)
					require.Empty(t, recorder.failure)
				})
			}
		})
	}
}

func TestConnectErrorRetainsBoundedDiagnostic(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		_, _ = w.Write([]byte(`{"code":"internal","message":"fixture schema rejected"}`))
	}))
	defer server.Close()
	_, err := callConnect(context.Background(), server.URL+"/test.Service/Read", nil)
	require.ErrorContains(t, err, "fixture schema rejected")
}
