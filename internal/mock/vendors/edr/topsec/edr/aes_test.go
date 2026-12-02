package mockvendor

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func topsecDevice(t *testing.T, handler http.Handler) (*executor.Executor, executor.Device) {
	t.Helper()
	pkg, report := pkgspec.Load("../../../../../../packages/edr/topsec-edr")
	require.Empty(t, report.Errors, report.String())
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	engine := executor.New(executor.Options{})
	t.Cleanup(engine.Close)
	return engine, executor.Device{ID: "topsec-aes", PackageRef: pkg,
		Config: map[string]any{"base_url": server.URL, "username": "demo"},
		Secret: map[string]any{"password": "fake-topsec-password", "aes_key": "fake0123456789012345678901234567", "aes_iv": "fake012345678901", "sign_salt": "fake-b3-protocol-salt"},
	}
}

func TestTopsecAESLoginAndClientQueries(t *testing.T) {
	var logins atomic.Int32
	handler := New(42, "fake-topsec-password")
	engine, dev := topsecDevice(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth/token" {
			logins.Add(1)
		}
		handler.ServeHTTP(w, r)
	}))
	result, err := engine.Invoke(context.Background(), dev, "clients.list", map[string]any{"first_load": true})
	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	row := result.Items[0].(map[string]any)
	require.Equal(t, "192.0.2.71", row["client_ip"])
	require.Equal(t, "fake-topsec-host", row["hostname"])
	detail, err := engine.Invoke(context.Background(), dev, "client.get", map[string]any{"client_id": "  client-71  "})
	require.NoError(t, err)
	details := detail.Data.(map[string]any)["data"].(map[string]any)["list"].([]any)
	require.Len(t, details, 1)
	require.Equal(t, "client-71", details[0].(map[string]any)["client_id"])
	require.EqualValues(t, 1, logins.Load(), "session must be reused")
}

func TestTopsecLoginTrimsCredentials(t *testing.T) {
	engine, dev := topsecDevice(t, New(42, "fake-topsec-password"))
	dev.Config["username"] = "  demo  "
	dev.Secret["password"] = "  fake-topsec-password  "
	_, err := engine.Invoke(context.Background(), dev, "clients.list", nil)
	require.NoError(t, err)
}

func TestTopsecAESRejectsWrongPasswordAndEncryptedResponses(t *testing.T) {
	t.Run("wrong password", func(t *testing.T) {
		engine, dev := topsecDevice(t, New(42, "fake-different-password"))
		_, err := engine.Invoke(context.Background(), dev, "clients.list", nil)
		require.ErrorContains(t, err, "SF_UPSTREAM_FORBIDDEN")
		require.NotContains(t, err.Error(), "fake-topsec-password")
	})
	for _, phase := range []string{"login", "query"} {
		t.Run(phase+" encrypted response", func(t *testing.T) {
			var queries atomic.Int32
			handler := New(42, "fake-topsec-password")
			engine, dev := topsecDevice(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/auth/token" {
					queries.Add(1)
				}
				if (phase == "login") == (r.URL.Path == "/auth/token") {
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"encryptStr":"fake-encrypted-response","token":"fake-must-not-use"}`))
					return
				}
				handler.ServeHTTP(w, r)
			}))
			_, err := engine.Invoke(context.Background(), dev, "clients.list", nil)
			require.Error(t, err)
			if phase == "login" {
				require.ErrorContains(t, err, "SF_UPSTREAM_AUTH")
				require.Zero(t, queries.Load())
			} else {
				require.ErrorContains(t, err, "SF_UPSTREAM_ERROR")
				require.EqualValues(t, 1, queries.Load())
			}
		})
	}
}

func TestTopsecManagedPaginationRejectsCallerPage(t *testing.T) {
	engine, dev := topsecDevice(t, New(42, "fake-topsec-password"))
	_, err := engine.Invoke(context.Background(), dev, "clients.list", map[string]any{"page": 2, "page_size": 100})
	require.ErrorContains(t, err, "SF_INPUT_INVALID")
}

func TestTopsecPlainListResponseVariants(t *testing.T) {
	for _, body := range []string{
		`{"list":[{"client_id":"fake-client"}],"total":1}`,
		`{"data":{"list":[{"client_id":"fake-client"}]}}`,
		`{"data":{}}`,
	} {
		t.Run(body, func(t *testing.T) {
			login := New(42, "fake-topsec-password")
			engine, dev := topsecDevice(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/auth/token" {
					login.ServeHTTP(w, r)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(body))
			}))
			result, err := engine.Invoke(context.Background(), dev, "clients.list", nil)
			require.NoError(t, err)
			if body == `{"data":{}}` {
				require.Empty(t, result.Items)
			} else {
				require.Len(t, result.Items, 1)
			}
		})
	}
}

func TestTopsecPaginationStaysInsideEncryptedBody(t *testing.T) {
	var pages []float64
	login := New(42, "fake-topsec-password")
	engine, dev := topsecDevice(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth/token" {
			login.ServeHTTP(w, r)
			return
		}
		payload, err := encryptedBody(r)
		if !assert.NoError(t, err) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		assert.Empty(t, r.URL.Query().Get("page"))
		assert.Empty(t, r.URL.Query().Get("page_size"))
		assert.EqualValues(t, 25, payload["page_size"])
		page, ok := payload["page"].(float64)
		if !assert.True(t, ok) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		pages = append(pages, page)
		count := 25
		if page == 2 {
			count = 1
		}
		rows := make([]any, count)
		for i := range rows {
			rows[i] = map[string]any{"client_id": "fake-client"}
		}
		w.Header().Set("Content-Type", "application/json")
		// Total is optional in the native plaintext response; a full page must
		// still advance to the next encrypted body rather than lose rows.
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"list": rows}})
	}))
	result, err := engine.Invoke(context.Background(), dev, "clients.list", nil)
	require.NoError(t, err)
	require.Len(t, result.Items, 26)
	require.Equal(t, []float64{1, 2}, pages)
	require.False(t, result.Truncated)
}
