package restful

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

// These tests catch incorrect package request construction, authentication and
// normalized capability output through the same import/query boundary as users.
// The SafeLine response contract is a provisional, independently authored fixture;
// its exact fields require device verification (see the package README).
func TestR4FlagshipPackagesOfflineCases(t *testing.T) {
	for _, name := range []string{"chaitin-safeline-v1-0-0", "sangfor-af-v8-0-85"} {
		t.Run(name, func(t *testing.T) {
			p, report := pkgspec.Load(flagshipPath(name))
			require.Empty(t, report.Errors, report.String())
			require.NotNil(t, p)
			result := pkgtest.Run(context.Background(), p, "")
			require.True(t, result.Success, "%+v", result)
			counts := map[string]int{}
			for _, c := range result.Cases {
				counts[c.Status]++
			}
			require.GreaterOrEqual(t, counts["PASS"], 7)
			require.Zero(t, counts["SKIPPED"])
			require.Equal(t, len(p.Cases), counts["PASS"])
			t.Logf("%s: %d PASS, %d SKIPPED", name, counts["PASS"], counts["SKIPPED"])
		})
	}
}

func TestR4FlagshipImportDeviceBlocklistRead(t *testing.T) {
	for _, name := range []string{"chaitin-safeline-v1-0-0", "sangfor-af-v8-0-85"} {
		t.Run(name, func(t *testing.T) { testFlagshipImport(t, name) })
	}
}

func testFlagshipImport(t *testing.T, name string) {
	t.Helper()
	f := newFixture(t)
	f.loginAndChange()
	archive := filepath.Join(t.TempDir(), name+".sfpkg")
	require.NoError(t, pkgspec.Pack(flagshipPath(name), archive))
	content, err := os.ReadFile(archive)
	require.NoError(t, err)
	status, imported := upload(t, f, content, true, "")
	require.Equal(t, http.StatusOK, status, "%+v", imported)
	require.Equal(t, true, imported["testsRun"])
	require.Equal(t, true, imported["tests"].(map[string]any)["success"])
	device := httptest.NewServer(flagshipDevice(name))
	t.Cleanup(device.Close)
	config := map[string]any{"base_url": device.URL, "block_group_id": "g1", "block_group_uuid": "g1", "block_group_enforced": true}
	secrets := map[string]any{"api_token": "fake-api-token"}
	if name == "sangfor-af-v8-0-85" {
		config["username"] = "fixture-user"
		secrets = map[string]any{"password": "fake-device-password"}
	}
	body, err := json.Marshal(map[string]any{"name": name, "packageName": name, "packageVersion": imported["package"].(map[string]any)["version"], "config": config, "secrets": secrets})
	require.NoError(t, err)
	saved, _ := f.request("POST", "/api/v1/devices", string(body), 200)
	query := `{"capability":"blocklist.read","selector":{"deviceIds":[` + idPath(saved["id"]) + `]},"input":{"target":"192.0.2.8"}}`
	result, _ := f.request("POST", "/api/v1/query/capability", query, 200)
	require.EqualValues(t, 1, result["summary"].(map[string]any)["ok"], "%+v", result)
	rows := result["results"].([]any)
	require.Len(t, rows, 1)
	items := rows[0].(map[string]any)["data"].(map[string]any)["items"].([]any)
	require.Len(t, items, 1)
	require.Equal(t, "192.0.2.8", items[0].(map[string]any)["target"])
	require.Equal(t, "ip", items[0].(map[string]any)["kind"])
	encoded, err := json.Marshal(result)
	require.NoError(t, err)
	require.NotContains(t, string(encoded), "fake-device-password")
	require.NotContains(t, string(encoded), "fake-session-token")
	require.NotContains(t, string(encoded), "fake-api-token")
	if name == "chaitin-safeline-v1-0-0" {
		result, _ = f.request("POST", "/api/v1/query/capability", `{"capability":"x-chaitin.waf.attack_log.read","selector":{"deviceIds":[`+idPath(saved["id"])+`]},"input":{"count":2,"offset":0}}`, 200)
		require.EqualValues(t, 1, result["summary"].(map[string]any)["ok"], "%+v", result)
		raw := result["results"].([]any)[0].(map[string]any)["data"].(map[string]any)["raw"].(map[string]any)
		require.Equal(t, "fixture-attack", raw["items"].([]any)[0].(map[string]any)["event_id"])
	}
}

func flagshipPath(name string) string {
	return filepath.Join("..", "..", "..", "packages", map[string]string{"chaitin-safeline-v1-0-0": "waf/chaitin-safeline-v1-0-0", "sangfor-af-v8-0-85": "firewall/sangfor-af-v8-0-85"}[name])
}

func flagshipDevice(name string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if name == "chaitin-safeline-v1-0-0" {
			if r.Method == "GET" && r.URL.Path == "/api/FilterV2API" && r.Header.Get("API-TOKEN") == "fake-api-token" && r.URL.Query().Get("count") == "2" && r.URL.Query().Get("offset") == "0" {
				_, _ = w.Write([]byte(`{"data":{"items":[{"event_id":"fixture-attack","action":"deny"}]}}`))
				return
			}
			if r.Method != "GET" || r.URL.Path != "/api/IPGroupAPI" || r.URL.Query().Get("id") != "g1" || r.Header.Get("API-TOKEN") != "fake-api-token" {
				http.Error(w, `{"err":"fixture request mismatch"}`, 400)
				return
			}
			_, _ = w.Write([]byte(`{"data":{"id":"g1","ips":["192.0.2.8","198.51.100.0/24"]}}`))
			return
		}
		if r.Method == "POST" && r.URL.Path == "/api/v1/namespaces/public/login" {
			var body map[string]any
			if json.NewDecoder(r.Body).Decode(&body) != nil || body["name"] != "fixture-user" || body["password"] != "fake-device-password" {
				http.Error(w, `{"code":401}`, 401)
				return
			}
			_, _ = w.Write([]byte(`{"code":0,"data":{"loginResult":{"token":"fake-session-token"}}}`))
			return
		}
		cookie, err := r.Cookie("token")
		if err != nil || cookie.Value != "fake-session-token" || r.Method != "GET" || r.URL.Path != "/api/v1/namespaces/public/ipgroups/g1" {
			http.Error(w, `{"code":401}`, 401)
			return
		}
		_, _ = w.Write([]byte(`{"code":0,"data":{"uuid":"g1","name":"managed-blocks","ipRanges":[{"start":"192.0.2.8","end":"192.0.2.8"},{"start":"198.51.100.4","end":"198.51.100.4"}]}}`))
	})
}

func TestR4AFBlocklistRejectsRangesInsteadOfReportingOnlyStart(t *testing.T) {
	p, report := pkgspec.Load(flagshipPath("sangfor-af-v8-0-85"))
	require.Empty(t, report.Errors, report.String())
	var selected pkgspec.TestCase
	for _, c := range p.Cases {
		if c.Name == "blocklist.read scenario 018" {
			selected = c
			break
		}
	}
	require.NotEmpty(t, selected.Name)
	selected.Name = "range is not a point IP"
	selected.Input = map[string]any{}
	selected.Mock[len(selected.Mock)-1].Respond.Body = map[string]any{
		"code": 0, "data": map[string]any{"uuid": "g1", "ipRanges": []any{map[string]any{"start": "192.0.2.8", "end": "192.0.2.20"}}},
	}
	selected.Expect = pkgspec.Expect{Success: false, Code: "SF_UPSTREAM_ERROR"}
	p.Cases = []pkgspec.TestCase{selected}
	result := pkgtest.Run(context.Background(), p, "")
	require.True(t, result.Success, "%+v", result)
}

func TestR4FlagshipPostDoesNotRetryUnknownMutationSemantics(t *testing.T) {
	for _, tt := range []struct{ name, operation string }{
		{"chaitin-safeline-v1-0-0", "address_group.add_member"}, {"sangfor-af-v8-0-85", "deny_list.add"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p, report := pkgspec.Load(flagshipPath(tt.name))
			require.Empty(t, report.Errors, report.String())
			var selected pkgspec.TestCase
			for _, c := range p.Cases {
				if c.Operation == tt.operation {
					selected = c
					break
				}
			}
			require.NotEmpty(t, selected.Name)
			selected.Mock[len(selected.Mock)-1].Respond.Status = 503
			selected.Expect = pkgspec.Expect{Success: false, Code: "SF_UPSTREAM_UNAVAILABLE"}
			p.Cases = []pkgspec.TestCase{selected}
			result := pkgtest.Run(context.Background(), p, "")
			require.True(t, result.Success, "%+v", result)
		})
	}
}

// R4 intentionally cannot execute mutations. Evaluating the actual package CEL
// still catches destructive rollback transforms without claiming an R5 run.
func TestR4FlagshipRollbackPreservesPriorMembership(t *testing.T) {
	for _, name := range []string{"chaitin-safeline-v1-0-0", "sangfor-af-v8-0-85"} {
		t.Run(name, func(t *testing.T) {
			p, report := pkgspec.Load(flagshipPath(name))
			require.Empty(t, report.Errors, report.String())
			for _, capID := range []string{"network.block_ip", "network.unblock_ip"} {
				binding := flagshipBinding(t, p, capID)
				for _, exists := range []bool{false, true} {
					vars := flagshipVariables(name, exists)
					undo := binding.Rollback[0]
					skip := flagshipEvaluate(t, undo.SkipIf, vars)
					require.Equal(t, (capID == "network.block_ip" && exists) || (capID == "network.unblock_ip" && !exists), skip, "%s prior membership=%t", capID, exists)
				}
				for _, precheck := range binding.Precheck[:2] {
					require.Equal(t, false, flagshipEvaluate(t, precheck.Expr, map[string]any{"config": map[string]any{}}))
				}
			}
		})
	}
}

func TestR4AFRollbackPreservesConcurrentUnrelatedMembers(t *testing.T) {
	p, report := pkgspec.Load(flagshipPath("sangfor-af-v8-0-85"))
	require.Empty(t, report.Errors, report.String())
	for _, tt := range []struct {
		capID                     string
		before, current, expected string
	}{
		{"network.block_ip", `[{"start":"198.51.100.4","end":"198.51.100.4"}]`, `[{"start":"198.51.100.4","end":"198.51.100.4"},{"start":"192.0.2.8","end":"192.0.2.8"},{"start":"203.0.113.9","end":"203.0.113.9"}]`, `[{"start":"198.51.100.4","end":"198.51.100.4"},{"start":"203.0.113.9","end":"203.0.113.9"}]`},
		{"network.unblock_ip", `[{"start":"198.51.100.4","end":"198.51.100.4"},{"start":"192.0.2.8","end":"192.0.2.8"}]`, `[{"start":"198.51.100.4","end":"198.51.100.4"},{"start":"203.0.113.9","end":"203.0.113.9"}]`, `[{"start":"198.51.100.4","end":"198.51.100.4"},{"start":"203.0.113.9","end":"203.0.113.9"},{"start":"192.0.2.8","end":"192.0.2.8"}]`},
	} {
		t.Run(tt.capID, func(t *testing.T) {
			binding := flagshipBinding(t, p, tt.capID)
			vars := map[string]any{"config": map[string]any{"block_group_uuid": "g1"}, "cap": map[string]any{"ip": "192.0.2.8"}, "steps": map[string]any{
				"current": map[string]any{"data": map[string]any{"ipRanges": flagshipJSON(t, tt.before)}}, "rollback_current": map[string]any{"data": map[string]any{"ipRanges": flagshipJSON(t, tt.current)}},
			}}
			restore := binding.Rollback[0]
			require.Equal(t, false, flagshipEvaluate(t, restore.SkipIf, vars))
			value, err := expr.New(expr.Options{}).Value(expr.Binding, restore.Input, false)
			require.NoError(t, err)
			evaluated, err := value.Eval(context.Background(), vars)
			require.NoError(t, err)
			require.Equal(t, flagshipJSON(t, tt.expected), evaluated.(map[string]any)["ipRanges"])
		})
	}
}

func flagshipBinding(t *testing.T, p *pkgspec.Package, id string) pkgspec.Binding {
	t.Helper()
	for _, b := range p.Bindings {
		if b.Capability == id {
			return b
		}
	}
	t.Fatalf("missing capability %s", id)
	return pkgspec.Binding{}
}
func flagshipVariables(name string, exists bool) map[string]any {
	entries := []any{}
	if exists {
		entries = append(entries, "192.0.2.8")
	}
	current := map[string]any{"ips": entries}
	if name == "sangfor-af-v8-0-85" {
		ranges := []any{}
		if exists {
			ranges = append(ranges, map[string]any{"start": "192.0.2.8", "end": "192.0.2.8"})
		}
		current = map[string]any{"ipRanges": ranges}
	}
	return map[string]any{"cap": map[string]any{"ip": "192.0.2.8"}, "steps": map[string]any{"current": map[string]any{"data": current}, "rollback_current": map[string]any{"data": map[string]any{"ipRanges": []any{}}}}}
}
func flagshipEvaluate(t *testing.T, source string, vars map[string]any) any {
	t.Helper()
	program, err := expr.New(expr.Options{}).Compile(expr.Binding, source)
	require.NoError(t, err)
	result, err := program.Eval(context.Background(), vars)
	require.NoError(t, err)
	return result
}
func flagshipJSON(t *testing.T, raw string) any {
	t.Helper()
	var value any
	require.NoError(t, json.Unmarshal([]byte(raw), &value))
	return value
}
