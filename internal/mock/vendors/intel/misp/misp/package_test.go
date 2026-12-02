package mockvendor

import (
	"context"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"strings"
	"testing"
)

func newClient(t *testing.T) (*executor.Executor, executor.Device) {
	t.Helper()
	p, report := pkgspec.Load("../../../../../../packages/intel/misp-misp")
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
		{"POST", "/events/restSearch", "{}", "wrong", 401},
		{"GET", "/unknown", "", "fake-root-mock-key", 404},
		{"POST", "/events/add", "{", "fake-root-mock-key", 400},
		{"POST", "/events/add", "{}", "fake-root-mock-key", 400},
		{"POST", "/events/add", "{} {}", "fake-root-mock-key", 400},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req.Header.Set("Authorization", tc.auth)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		require.Equal(t, tc.want, w.Code, tc.path+" "+tc.body)
		require.NotContains(t, w.Body.String(), "fake-root-mock-key")
	}
}

func TestMISPWriteThenSearch(t *testing.T) {
	e, d := newClient(t)
	found := call(t, e, d, "attributes.search", map[string]any{"filters": map[string]any{"value": "fresh-observable.example"}})
	require.Empty(t, found.Items)
	created := call(t, e, d, "events.create", map[string]any{"event": map[string]any{"info": "Investigation evidence"}})
	event := created.Data.(map[string]any)["Event"].(map[string]any)
	id := event["id"].(string)
	attr := call(t, e, d, "attributes.add", map[string]any{"event_id": id, "attribute": map[string]any{"type": "domain", "value": "fresh-observable.example", "Tag": []any{map[string]any{"name": "fresh-tag"}}}})
	require.Equal(t, "fresh-observable.example", attr.Data.(map[string]any)["Attribute"].(map[string]any)["value"])
	found = call(t, e, d, "attributes.search", map[string]any{"filters": map[string]any{"value": "fresh-observable.example"}})
	require.Len(t, found.Items, 1)
	require.Equal(t, id, found.Items[0].(map[string]any)["event_id"])
	found = call(t, e, d, "events.search", map[string]any{"filters": map[string]any{"value": "fresh-observable.example"}})
	require.Len(t, found.Items, 1)
	event = call(t, e, d, "events.get", map[string]any{"event_id": id}).Data.(map[string]any)["Event"].(map[string]any)
	require.Len(t, event["Attribute"], 1)
	tags := call(t, e, d, "tags.search", map[string]any{"name": "fresh"})
	require.Len(t, tags.Items, 1)
	other := call(t, e, d, "attributes.search", map[string]any{"filters": map[string]any{"value": "not-created.example"}})
	require.Empty(t, other.Items)
	_, err := e.Invoke(context.Background(), d, "attributes.add", map[string]any{"event_id": "missing", "attribute": map[string]any{"type": "domain", "value": "orphan.example"}})
	require.Error(t, err)
}

func TestMISPEventPreservesInlineAttributeAndMetadata(t *testing.T) {
	e, d := newClient(t)
	result := call(t, e, d, "events.create", map[string]any{"event": map[string]any{"info": "Inline observations", "date": "2026-03-01", "published": true, "Attribute": []any{map[string]any{"type": "domain", "value": "inline.example"}}}})
	event := result.Data.(map[string]any)["Event"].(map[string]any)
	require.Equal(t, "2026-03-01", event["date"])
	require.Equal(t, true, event["published"])
	found := call(t, e, d, "attributes.search", map[string]any{"filters": map[string]any{"value": "inline.example"}})
	require.Len(t, found.Items, 1)
}

func TestMISPPaginationDoesNotRepeatAttributes(t *testing.T) {
	e, d := newClient(t)
	event := call(t, e, d, "events.create", map[string]any{"event": map[string]any{"info": "Paged collection"}}).Data.(map[string]any)["Event"].(map[string]any)
	for _, value := range []string{"first.example", "second.example"} {
		call(t, e, d, "attributes.add", map[string]any{"event_id": event["id"], "attribute": map[string]any{"type": "domain", "value": value}})
	}
	first := call(t, e, d, "attributes.search", map[string]any{"filters": map[string]any{"page": "1", "limit": "1"}})
	second := call(t, e, d, "attributes.search", map[string]any{"filters": map[string]any{"page": "2", "limit": "1"}})
	require.Len(t, first.Items, 1)
	require.Len(t, second.Items, 1)
	require.NotEqual(t, first.Items[0].(map[string]any)["id"], second.Items[0].(map[string]any)["id"])
}
