package itop

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func send(t *testing.T, h http.Handler, operation string, fields map[string]any, key, stimulus string) *httptest.ResponseRecorder {
	t.Helper()
	q := map[string]any{"operation": operation, "class": "UserRequest", "output_fields": ticketFields}
	if fields != nil {
		q["fields"] = fields
		q["comment"] = "synthetic review"
	}
	if key != "" {
		q["key"] = key
	}
	if stimulus != "" {
		q["stimulus"] = stimulus
	}
	data, err := json.Marshal(q)
	require.NoError(t, err)
	form := url.Values{"auth_user": {"demo"}, "auth_pwd": {"fake-itop-password"}, "json_data": {string(data)}}
	r := httptest.NewRequest("POST", "/webservices/rest.php?version=1.3", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

const ticketFields = "ref,title,status,priority,impact,urgency,org_id,caller_id,team_id,agent_id,service_id,servicesubcategory_id,start_date,last_update,resolution_date,public_log,private_log"

func TestR22bITopStrictStateAndRequiredFields(t *testing.T) {
	h := New(22, "fake-itop-password")
	require.Equal(t, 200, send(t, h, "core/get", nil, "1", "").Code)
	require.Equal(t, 400, send(t, h, "core/create", map[string]any{"title": "Missing organization"}, "", "").Code)
	require.Equal(t, 400, send(t, h, "core/update", map[string]any{"status": "closed"}, "1", "").Code)
	require.Equal(t, 400, send(t, h, "core/apply_stimulus", map[string]any{}, "1", "ev_close").Code)
	require.Equal(t, 400, send(t, h, "core/apply_stimulus", map[string]any{}, "1", "ev_assign").Code)
	w := send(t, h, "core/apply_stimulus", map[string]any{"solution": "Reviewed", "resolution_code": "assistance", "service_id": "1"}, "1", "ev_resolve")
	require.Equal(t, 200, w.Code, w.Body.String())
	require.Equal(t, 200, send(t, h, "core/apply_stimulus", map[string]any{}, "1", "ev_close").Code)
	require.Equal(t, 400, send(t, h, "core/apply_stimulus", map[string]any{}, "1", "ev_reopen").Code)
}
