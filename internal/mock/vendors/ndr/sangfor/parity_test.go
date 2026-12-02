package sangformock_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

type parityFixture struct {
	SFP struct {
		Operation string         `json:"operation"`
		Input     map[string]any `json:"input"`
		Config    map[string]any `json:"config"`
		Secret    map[string]any `json:"secret"`
		Setup     []struct {
			Operation string         `json:"operation"`
			Input     map[string]any `json:"input"`
		} `json:"setup"`
	} `json:"sfp"`
	Upstream []struct {
		Method string `json:"method"`
		Path   string `json:"path"`
		Status int    `json:"status"`
		Body   any    `json:"body"`
	} `json:"upstream"`
}

func TestV2ParityCoversEveryOperationAsPrimaryCall(t *testing.T) {
	const root = "../../../../../packages/ndr/sangfor-xdr-v2-0-45"
	p, report := pkgspec.Load(root)
	require.Empty(t, report.Errors)
	files, err := filepath.Glob(filepath.Join(root, "tests/parity/*.json"))
	require.NoError(t, err)
	covered := map[string]bool{}
	for _, file := range files {
		if filepath.Base(file) == "report.json" {
			continue
		}
		raw, err := os.ReadFile(file)
		require.NoError(t, err)
		var fixture parityFixture
		require.NoError(t, json.Unmarshal(raw, &fixture))
		covered[fixture.SFP.Operation] = true
	}
	for _, operation := range p.Operations {
		require.True(t, covered[operation.ID], "operation %s appears only in setup or is missing", operation.ID)
	}
}

// This only verifies the authored SFP side. It makes no reference-parity claim.
func TestParityFixturesAreRunnable(t *testing.T) {
	for _, product := range []string{"sip", "xdr-apps-api", "xdr-v2-0-45"} {
		root := filepath.Join("../../../../../packages/ndr", "sangfor-"+product)
		p, report := pkgspec.Load(root)
		require.Empty(t, report.Errors)
		files, err := filepath.Glob(filepath.Join(root, "tests/parity/*.json"))
		require.NoError(t, err)
		for _, file := range files {
			if filepath.Base(file) == "report.json" {
				continue
			}
			t.Run(product+"/"+filepath.Base(file), func(t *testing.T) {
				raw, err := os.ReadFile(file)
				require.NoError(t, err)
				var c parityFixture
				require.NoError(t, json.Unmarshal(raw, &c))
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					for _, route := range c.Upstream {
						if route.Method == r.Method && route.Path == r.URL.EscapedPath() {
							w.Header().Set("Content-Type", "application/json")
							w.WriteHeader(route.Status)
							require.NoError(t, json.NewEncoder(w).Encode(route.Body))
							return
						}
					}
					t.Errorf("unmatched %s %s", r.Method, r.URL.EscapedPath())
					http.NotFound(w, r)
				}))
				defer server.Close()
				c.SFP.Config["base_url"] = server.URL
				ex := executor.New(executor.Options{})
				defer ex.Close()
				device := executor.Device{ID: file, PackageRef: p, Config: c.SFP.Config, Secret: c.SFP.Secret}
				for _, step := range c.SFP.Setup {
					_, err = ex.Invoke(context.Background(), device, step.Operation, step.Input)
					require.NoError(t, err)
				}
				_, err = ex.Invoke(context.Background(), device, c.SFP.Operation, c.SFP.Input)
				require.NoError(t, err)
			})
		}
	}
}
