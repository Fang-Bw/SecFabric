package zentao

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStrictZenTaoV1(t *testing.T) {
	h := New(42, "fake-zentao-password")
	request := func(method, path string, body any, token string) *httptest.ResponseRecorder {
		data, err := json.Marshal(body)
		require.NoError(t, err)
		r := httptest.NewRequest(method, "/api.php/v1"+path, strings.NewReader(string(data)))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Token", token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	require.Equal(t, 401, request("GET", "/tickets", nil, "").Code)
	require.Equal(t, 401, request("POST", "/tokens", map[string]any{"account": "demo", "password": "wrong"}, "").Code)
	login := request("POST", "/tokens", map[string]any{"account": "demo", "password": "fake-zentao-password"}, "")
	require.Equal(t, 201, login.Code)
	var auth map[string]any
	require.NoError(t, json.Unmarshal(login.Body.Bytes(), &auth))
	token := auth["token"].(string)
	require.Equal(t, 400, request("POST", "/products/1/bugs", map[string]any{"title": "Missing required severity"}, token).Code)
	require.Equal(t, 400, request("POST", "/bugs/1/close", map[string]any{"comment": "Not resolved"}, token).Code)
	require.Equal(t, 400, request("PUT", "/tickets/1", map[string]any{"pri": 1}, token).Code, "v1 does not document pri writes to tickets")
	require.Equal(t, 404, request("POST", "/tickets/1/close", map[string]any{}, token).Code, "must not invent a v1 route")
	require.Equal(t, 400, request("GET", "/products/1/bugs?page=0&limit=2", nil, token).Code)
	for _, step := range []struct {
		method, path string
		body         any
	}{
		{"POST", "/bugs/1/resolve", map[string]any{"resolution": "fixed", "resolvedBuild": "trunk", "comment": "Fixed"}},
		{"POST", "/bugs/1/close", map[string]any{"comment": "Validated"}},
		{"POST", "/bugs/1/active", map[string]any{"comment": "Reopen", "openedBuild": "trunk"}},
	} {
		require.Equal(t, 200, request(step.method, step.path, step.body, token).Code)
	}
}

func TestBugListUsesDocumentedStatusObject(t *testing.T) {
	h := New(42, "fake-zentao-password")
	r := httptest.NewRequest("GET", "/api.php/v1/products/1/bugs?page=1&limit=1", nil)
	r.Header.Set("Token", "fake-zentao-session-42")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	require.Equal(t, 200, w.Code)
	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	first := body["bugs"].([]any)[0].(map[string]any)
	require.Equal(t, map[string]any{"code": "active", "name": "Active"}, first["status"])
}
