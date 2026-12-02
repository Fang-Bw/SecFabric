package mockvendor

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func newClient(t *testing.T) (*executor.Executor, executor.Device) {
	t.Helper()
	p, report := pkgspec.Load("../../../../../../packages/intel/filigran-opencti")
	require.Empty(t, report.Errors, report.String())
	s := httptest.NewServer(New(42, "fake-root-mock-key"))
	t.Cleanup(s.Close)
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	return e, executor.Device{ID: "root-mock", PackageRef: p, Config: map[string]any{"base_url": s.URL}, Secret: map[string]any{"api_key": "fake-root-mock-key"}}
}
func call(t *testing.T, e *executor.Executor, d executor.Device, op string, input map[string]any) executor.Result {
	t.Helper()
	r, err := e.Invoke(context.Background(), d, op, input)
	require.NoError(t, err, op)
	return r
}
func TestMockRejectsInvalidRequests(t *testing.T) {
	h := New(42, "fake-root-mock-key")
	for _, tc := range []struct {
		method, path, body, auth string
		want                     int
	}{
		{"POST", "/graphql", "{}", "wrong", 401},
		{"GET", "/unknown", "", "Bearer fake-root-mock-key", 404},
		{"POST", "/graphql", "{", "Bearer fake-root-mock-key", 400},
		{"POST", "/graphql", "{}", "Bearer fake-root-mock-key", 400},
		{"POST", "/graphql", "{} {}", "Bearer fake-root-mock-key", 400},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req.Header.Set("Authorization", tc.auth)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		require.Equal(t, tc.want, w.Code, tc.path+" "+tc.body)
		require.NotContains(t, w.Body.String(), "fake-root-mock-key")
	}
}

func TestOpenCTICreateThenSearch(t *testing.T) {
	e, d := newClient(t)
	for _, test := range []struct {
		create, search, key string
		input               map[string]any
	}{
		{"indicators.create", "indicators.search", "indicatorAdd", map[string]any{"name": "fresh-observable.example", "pattern_type": "stix", "pattern": "[domain-name:value = 'fresh-observable.example']", "indicator_types": []any{"malicious-activity"}, "score": 65}},
		{"observables.create", "observables.search", "stixCyberObservableAdd", map[string]any{"type": "Domain-Name", "value": "fresh-observable.example"}},
		{"reports.create", "reports.search", "reportAdd", map[string]any{"name": "fresh-observable.example", "published": "2026-10-07T00:00:00Z"}},
	} {
		require.Empty(t, call(t, e, d, test.search, map[string]any{"search": "fresh-observable.example"}).Items)
		created := call(t, e, d, test.create, test.input)
		node := created.Data.(map[string]any)["data"].(map[string]any)[test.key].(map[string]any)
		require.NotEmpty(t, node["id"])
		found := call(t, e, d, test.search, map[string]any{"search": "fresh-observable.example"})
		require.Len(t, found.Items, 1)
		require.Equal(t, node["id"], found.Items[0].(map[string]any)["id"])
		require.Empty(t, call(t, e, d, test.search, map[string]any{"search": "uncreated.example"}).Items)
	}
}
func TestGraphQLRejectsUnrecognizedOperation(t *testing.T) {
	r := httptest.NewRequest("POST", "/graphql", strings.NewReader(`{"query":"mutation { wipeEverything }","variables":{}}`))
	r.Header.Set("Authorization", "Bearer fake-root-mock-key")
	w := httptest.NewRecorder()
	New(42, "fake-root-mock-key").ServeHTTP(w, r)
	require.Equal(t, 400, w.Code)
}

func TestSearchHandlesEscapedNamesAndTypeFilters(t *testing.T) {
	e, d := newClient(t)
	name := `quoted "indicator" example`
	call(t, e, d, "indicators.create", map[string]any{"name": name, "pattern_type": "stix", "pattern": "[domain-name:value = 'quoted.example']", "indicator_types": []any{"malicious-activity"}})
	found := call(t, e, d, "indicators.search", map[string]any{"search": name, "types": []any{"malicious-activity"}})
	require.Len(t, found.Items, 1)
	absent := call(t, e, d, "indicators.search", map[string]any{"types": []any{"anomalous-activity"}})
	require.Empty(t, absent.Items)
}
func TestGraphQLRejectsNonStringIndicatorTypes(t *testing.T) {
	query := `{"query":"mutation { indicatorAdd(input: {name: \"bad\", pattern_type: \"stix\", pattern: \"bad\", indicator_types: [7]}) { id } }"}`
	request := httptest.NewRequest("POST", "/graphql", strings.NewReader(query))
	request.Header.Set("Authorization", "Bearer fake-root-mock-key")
	w := httptest.NewRecorder()
	New(42, "fake-root-mock-key").ServeHTTP(w, request)
	require.Equal(t, 400, w.Code)
}

func TestOpenCTIObservablePaginationAndFileHash(t *testing.T) {
	e, d := newClient(t)
	for _, value := range []string{"first.example", "second.example"} {
		call(t, e, d, "observables.create", map[string]any{"type": "Domain-Name", "value": value})
	}
	first := call(t, e, d, "observables.search", map[string]any{"first": 1, "types": []any{"Domain-Name"}})
	second := call(t, e, d, "observables.search", map[string]any{"first": 1, "cursor": "1", "types": []any{"Domain-Name"}})
	require.Len(t, first.Items, 1)
	require.Len(t, second.Items, 1)
	require.NotEqual(t, first.Items[0], second.Items[0])
	require.EqualValues(t, 2, first.Total)
	hash := "0123456789abcdef0123456789abcdef"
	call(t, e, d, "observables.create", map[string]any{"type": "File", "value": hash})
	found := call(t, e, d, "observables.search", map[string]any{"search": hash, "types": []any{"File"}})
	require.Empty(t, found.Items, "File values lack a confirmed normalized IOC type")
	require.Equal(t, hash, rawObservable(t, found)["observable_value"])
	require.EqualValues(t, 1, found.Total)
}

func TestOpenCTIEmailAddressField(t *testing.T) {
	e, d := newClient(t)
	call(t, e, d, "observables.create", map[string]any{"type": "Email-Addr", "value": "analyst@example.invalid"})
	result := call(t, e, d, "observables.search", map[string]any{"search": "analyst@example.invalid", "types": []any{"Email-Addr"}})
	require.Empty(t, result.Items, "email is outside the standard intel IOC enum")
	node := rawObservable(t, result)
	require.Equal(t, "Email-Addr", node["entity_type"])
	require.Equal(t, "analyst@example.invalid", node["observable_value"])
}

func rawObservable(t *testing.T, result executor.Result) map[string]any {
	t.Helper()
	data := result.Data.(map[string]any)["data"].(map[string]any)
	edges := data["stixCyberObservables"].(map[string]any)["edges"].([]any)
	require.Len(t, edges, 1, "unsupported normalized types remain in native result data")
	return edges[0].(map[string]any)["node"].(map[string]any)
}
