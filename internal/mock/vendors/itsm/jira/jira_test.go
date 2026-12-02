package jira

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStrictJiraRequestContracts(t *testing.T) {
	for _, cloud := range []bool{true, false} {
		t.Run(map[bool]string{true: "cloud", false: "dc"}[cloud], func(t *testing.T) {
			s := newServer(42, "fake-jira-token", cloud)
			prefix := "/rest/api/2"
			if cloud {
				prefix = "/rest/api/3"
			}
			request := func(method, path string, body any, auth bool) *httptest.ResponseRecorder {
				b, err := json.Marshal(body)
				require.NoError(t, err)
				r := httptest.NewRequest(method, prefix+path, strings.NewReader(string(b)))
				if auth {
					if cloud {
						r.SetBasicAuth("fake-jira@example.invalid", "fake-jira-token")
					} else {
						r.Header.Set("Authorization", "Bearer fake-jira-token")
					}
				}
				w := httptest.NewRecorder()
				s.ServeHTTP(w, r)
				return w
			}
			require.Equal(t, 401, request(http.MethodGet, "/serverInfo", nil, false).Code)
			require.Equal(t, 400, request(http.MethodPost, "/issue", map[string]any{"fields": map[string]any{"summary": "Missing required fields"}}, true).Code)
			wrongText := any(document("Wrong format"))
			if cloud {
				wrongText = "Plain text is not ADF"
			}
			require.Equal(t, 400, request(http.MethodPost, "/issue/SF-1/comment", map[string]any{"body": wrongText}, true).Code)
			require.Equal(t, 400, request(http.MethodPost, "/issue/SF-1/transitions", map[string]any{"transition": map[string]any{"id": "522"}}, true).Code, "open issue cannot skip resolution")
			require.Equal(t, 400, request(http.MethodPut, "/issue/SF-1", map[string]any{"fields": map[string]any{"priority": map[string]any{"name": "nonexistent"}}}, true).Code)
			search := "/search"
			if cloud {
				search += "/jql"
			}
			require.Equal(t, 400, request(http.MethodGet, search+"?maxResults=2&startAt=0", nil, true).Code, "empty JQL rejected")
		})
	}
}
