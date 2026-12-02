package mockvendor

import (
	"context"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const packagePath = "../../../../../../packages/cloud/kubernetes-kubernetes-api-v1"

func TestPackageContract(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	result := pkgtest.Run(context.Background(), p, "")
	require.GreaterOrEqual(t, len(result.Cases), 8)
	for _, c := range result.Cases {
		require.Equal(t, "PASS", c.Status, c.Name+": "+c.Message)
	}
}
func TestExecutorAgainstVendorMock(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	server := httptest.NewServer(New(71, "fake-observe-token"))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	device := executor.Device{ID: "fixture", PackageRef: p, Config: map[string]any{"base_url": "http://mock", "tls_verify": true}, Secret: map[string]any{"token": "fake-observe-token"}}
	device.Config["base_url"] = server.URL
	ctx := expr.WithNow(context.Background(), time.Date(2026, 10, 8, 0, 0, 0, 0, time.UTC))
	r := runner.New(e)
	for _, binding := range p.Bindings {
		_, err := r.Execute(ctx, device, binding.Capability, nil, 0)
		require.NoError(t, err, binding.Capability)
	}
	for _, dataset := range p.Datasets {
		out, err := e.Invoke(ctx, device, dataset.Operation, nil)
		require.NoError(t, err, dataset.ID)
		require.NotEmpty(t, out.Items, dataset.ID)
		for _, item := range out.Items {
			row, err := dataset.Normalize(ctx, item)
			require.NoError(t, err, dataset.ID)
			require.NotEmpty(t, row["event_time"])
		}
	}
	device.ID = "bad"
	device.Secret = map[string]any{"token": "wrong-fake", "password": "wrong-fake"}
	_, err := e.Invoke(ctx, device, "namespaces.list", nil)
	require.Error(t, err)
}

func TestMockAuthenticationGate(t *testing.T) {
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/v1/namespaces", nil)
	New(71, "fake-observe-token").ServeHTTP(w, req)
	require.Equal(t, 401, w.Code, "unauthenticated protocol requests must be rejected")
}

// The first request must omit an absent cursor, and collection must still follow
// a returned token without emitting an HTTP GET body.
func TestCursorCollectionUsesExactQueryAndNoGETBody(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	requests := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(400)
			return
		}
		requests <- r.URL.RequestURI() + "|" + string(body)
		w.Header().Set("Content-Type", "application/json")
		response := `{"items":[{"metadata":{"uid":"first"}}],"metadata":{"continue":"page-2"}}`
		if r.URL.Query().Get("continue") == "page-2" {
			response = `{"items":[{"metadata":{"uid":"second"}}],"metadata":{"continue":""}}`
		}
		_, _ = w.Write([]byte(response))
	}))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	result, err := e.Invoke(context.Background(), executor.Device{ID: "pagination", PackageRef: p, Config: map[string]any{"base_url": server.URL}, Secret: map[string]any{"token": "fake-pagination-token"}}, "pods.list", nil)
	require.NoError(t, err)
	require.Len(t, result.Items, 2)
	require.Equal(t, "/api/v1/pods?limit=1000|", <-requests)
	require.Equal(t, "/api/v1/pods?continue=page-2&limit=1000|", <-requests)
}
