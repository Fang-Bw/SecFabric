package blueking

import (
	"encoding/json"
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStrictGatewayAndTransitions(t *testing.T) {
	h := New(42, "fake-secret")
	request := func(method, path, body string, auth bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://mock/api/c/compapi/v2/itsm/"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if auth {
			r.Header.Set("X-Bkapi-Authorization", `{"bk_app_code":"fake-blueking-app","bk_app_secret":"fake-secret","bk_username":"demo"}`)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	require.Equal(t, 401, request("GET", "get_ticket_info/?sn=SF-1", "", false).Code)
	require.Equal(t, 405, request("POST", "get_ticket_info/", `{"sn":"SF-1"}`, true).Code)
	require.Equal(t, 400, request("POST", "create_ticket/", `{"service_id":7,"creator":"demo","fields":[]}`, true).Code)
	require.Equal(t, 400, request("POST", "operate_ticket/", `{"sn":"SF-1","operator":"demo","action_type":"TERMINATE"}`, true).Code)
	require.Equal(t, 409, request("POST", "operate_ticket/", `{"sn":"SF-2","operator":"demo","action_type":"WITHDRAW"}`, true).Code)
	require.Equal(t, 400, request("POST", "get_tickets/", `{"page":0,"page_size":2}`, true).Code)
	require.Equal(t, 200, request("POST", "operate_ticket/", `{"sn":"SF-1","operator":"demo","action_type":"SUSPEND","action_message":"Investigating"}`, true).Code)
	require.Equal(t, 200, request("POST", "operate_ticket/", `{"sn":"SF-1","operator":"demo","action_type":"UNSUSPEND"}`, true).Code)
	var form struct {
		Data struct {
			Fields []map[string]any `json:"fields"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(request("GET", "get_service_detail/?service_id=7", "", true).Body.Bytes(), &form))
	for _, field := range form.Data.Fields {
		if field["key"] == "assets" {
			require.NotEqual(t, "REQUIRE", field["validate_type"])
		}
	}
}
