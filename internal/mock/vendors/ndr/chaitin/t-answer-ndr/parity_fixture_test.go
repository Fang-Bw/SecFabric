package mockvendor

import (
	"bytes"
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

const parityPackagePath = "../../../../../../packages/ndr/chaitin-t-answer-ndr"

type parityFixture struct {
	Reference struct {
		Input map[string]any `json:"input"`
	} `json:"reference"`
	SFP struct {
		Operation string         `json:"operation"`
		Input     map[string]any `json:"input"`
		Config    map[string]any `json:"config"`
		Secret    map[string]any `json:"secret"`
	} `json:"sfp"`
}

func readParityFixture(t *testing.T, name string) parityFixture {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(parityPackagePath, "tests", "parity", name+".json"))
	require.NoError(t, err)
	var f parityFixture
	require.NoError(t, json.Unmarshal(body, &f))
	return f
}

func TestParityFixturesPreserveComparableNativeQueryParameters(t *testing.T) {
	p, report := pkgspec.Load(parityPackagePath)
	require.Empty(t, report.Errors, report.String())
	cases := []struct {
		name, want string
	}{
		{"list_alerts", `{"offset":0,"count":200,"sort":[]}`},
		{"list_assets", `{"offset":0,"count":200,"tag_id":[]}`},
		{"list_asset_tags", `{"offset":0}`},
		{"list_discovered_assets", `{"offset":0,"count":200,"service":[],"tag_id":[]}`},
		{"search_attack_records", `{"offset":0,"count":20,"sort":[{"ascending":false,"field":"timestamp"}],"time_range_start":1791244800000,"time_range_end":1791331200000}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := readParityFixture(t, tc.name)
			requests := make(chan json.RawMessage, 2)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var request struct {
					Params json.RawMessage `json:"params"`
				}
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					http.Error(w, "invalid request", http.StatusBadRequest)
					return
				}
				requests <- request.Params
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"result":{"data":[{"id":"fixture-17"}],"total":1}}`))
			}))
			t.Cleanup(server.Close)
			e := executor.New(executor.Options{})
			t.Cleanup(e.Close)
			f.SFP.Config["base_url"] = server.URL
			d := executor.Device{ID: "parity-fixture", PackageRef: p, Config: f.SFP.Config, Secret: f.SFP.Secret}
			_, err := e.Invoke(context.Background(), d, f.SFP.Operation, f.SFP.Input)
			require.NoError(t, err)
			require.Len(t, requests, 1)
			require.JSONEq(t, tc.want, string(<-requests), "native SFP query must match the reference query")
			raw, ok := f.Reference.Input["rawParamsJson"].(string)
			require.True(t, ok)
			require.JSONEq(t, tc.want, raw, "explicit reference native parameters must describe the same query")
		})
	}
}

func TestParityDeleteAllFixturesUseRawRequestEnvelope(t *testing.T) {
	for _, name := range []string{"delete_all_block_rules", "delete_all_firewall_white_list"} {
		t.Run(name, func(t *testing.T) {
			f := readParityFixture(t, name)
			body, err := json.Marshal(f.Reference.Input)
			require.NoError(t, err)
			var envelope struct {
				RawParamsJSON string `json:"rawParamsJson"`
			}
			decoder := json.NewDecoder(bytes.NewReader(body))
			decoder.DisallowUnknownFields()
			require.NoError(t, decoder.Decode(&envelope), "these reference RPCs only accept the raw JSON envelope")
			native, err := json.Marshal(f.SFP.Input)
			require.NoError(t, err)
			require.JSONEq(t, `{"ids":[17]}`, envelope.RawParamsJSON)
			require.JSONEq(t, envelope.RawParamsJSON, string(native))
		})
	}
}
