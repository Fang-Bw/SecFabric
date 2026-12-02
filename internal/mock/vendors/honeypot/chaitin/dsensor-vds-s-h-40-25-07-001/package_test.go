package mockvendor

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func TestProtocolContract(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/honeypot/chaitin-dsensor-vds-s-h-40-25-07-001")
	require.Empty(t, report.Errors, report.String())
	require.GreaterOrEqual(t, len(p.Operations), 25)
	require.Len(t, p.Interfaces, len(p.Operations))
	for _, entry := range p.Interfaces {
		require.Equal(t, "confirmed", entry.Status)
		require.NotEmpty(t, entry.Note)
	}
	result := pkgtest.Run(context.Background(), p, "")
	require.GreaterOrEqual(t, len(result.Cases), 25)
	for _, c := range result.Cases {
		require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
	}
}

func TestHoneynetListOmitsGETBody(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/honeypot/chaitin-dsensor-vds-s-h-40-25-07-001")
	require.Empty(t, report.Errors)
	bodies := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		bodies <- string(b)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":[]}`)
	}))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "get-body", PackageRef: p, Config: map[string]any{"base_url": server.URL}, Secret: map[string]any{"api_token": "fake-domestic-key"}}
	_, err := e.Invoke(context.Background(), d, "query_dsensor_honeynet_list", map[string]any{})
	require.NoError(t, err)
	require.Empty(t, <-bodies)
}
