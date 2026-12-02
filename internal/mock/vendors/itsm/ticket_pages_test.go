package itsm_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/mock/vendors/itsm/blueking"
	"github.com/JimWen/secfabric/internal/mock/vendors/itsm/glpi"
	"github.com/JimWen/secfabric/internal/mock/vendors/itsm/jira"
	"github.com/JimWen/secfabric/internal/mock/vendors/itsm/servicenow"
	"github.com/stretchr/testify/require"
)

const unsafeTitle = "Alert <script>title()</script>"
const unsafeDescription = "Evidence <script>description()</script>\nSecond line"
const unsafeComment = "Follow-up <script>comment()</script>"

type pageFixture struct {
	handler            http.Handler
	auth               func(*http.Request)
	page, missing, api string
	appendComment      func(*testing.T, string)
	want               []string
}

func call(h http.Handler, auth func(*http.Request), method, path string, body any) *httptest.ResponseRecorder {
	data, _ := json.Marshal(body)
	r := httptest.NewRequest(method, "http://mock"+path, bytes.NewReader(data))
	r.Header.Set("Content-Type", "application/json")
	if auth != nil {
		auth(r)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func result(t *testing.T, w *httptest.ResponseRecorder, status int) map[string]any {
	t.Helper()
	require.Equal(t, status, w.Code, w.Body.String())
	var out map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
	return out
}
func snFixture(t *testing.T, table string) pageFixture {
	h := servicenow.New(42, "fake-page-password")
	auth := func(r *http.Request) { r.SetBasicAuth("demo", "fake-page-password") }
	query := "?sysparm_display_value=false&sysparm_exclude_reference_link=true"
	api := "/api/now/v1/table/" + table
	row := result(t, call(h, auth, "POST", api+query, map[string]string{"short_description": unsafeTitle, "description": unsafeDescription, "impact": "2", "urgency": "2", "assignment_group": "00000000000000000000000000000011", "assigned_to": "00000000000000000000000000000012"}), 201)["result"].(map[string]any)
	id := row["sys_id"].(string)
	return pageFixture{h, auth, "/" + table + ".do?sys_id=" + id, "/" + table + ".do?sys_id=ffffffffffffffffffffffffffffffff", api + query, func(t *testing.T, value string) {
		result(t, call(h, auth, "PATCH", api+"/"+id+query, map[string]string{"comments": value, "work_notes": "Internal " + value}), 200)
	}, []string{row["number"].(string), table, "Example Operations", "Example Analyst", "2026-10-15", "Internal"}}
}
func jiraFixture(t *testing.T, cloud bool) pageFixture {
	h := jira.NewDC(42, "fake-page-password")
	api := "/rest/api/2/issue"
	auth := func(r *http.Request) { r.Header.Set("Authorization", "Bearer fake-page-password") }
	format := func(s string) any { return s }
	if cloud {
		h = jira.NewCloud(42, "fake-page-password")
		api = "/rest/api/3/issue"
		auth = func(r *http.Request) { r.SetBasicAuth("fake-jira@example.invalid", "fake-page-password") }
		format = func(s string) any {
			return map[string]any{"type": "doc", "version": 1, "content": []any{map[string]any{"type": "paragraph", "content": []any{map[string]any{"type": "text", "text": s}}}}}
		}
	}
	result(t, call(h, auth, "POST", api, map[string]any{"fields": map[string]any{"project": map[string]string{"key": "SF"}, "issuetype": map[string]string{"name": "Task"}, "summary": unsafeTitle, "description": format(unsafeDescription), "priority": map[string]string{"name": "High"}, "customfield_10001": "Blue team", "assignee": map[string]string{"accountId": "fake-owner", "name": "fake-owner"}}}), 201)
	return pageFixture{h, auth, "/browse/SF-4", "/browse/SF-99999", api + "/SF-4", func(t *testing.T, value string) {
		result(t, call(h, auth, "POST", api+"/SF-4/comment", map[string]any{"body": format(value)}), 201)
	}, []string{"SF-4", "Task", "High", "Blue team", "fake-owner", "Open"}}
}
func glpiFixture(t *testing.T) pageFixture {
	h := glpi.New(42, "fake-page-password")
	r := httptest.NewRequest("POST", "http://mock/api.php/token", strings.NewReader("grant_type=password&scope=api&client_id=fake-glpi-client&client_secret=fake-page-password&username=demo&password=fake-page-password"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	require.Equal(t, 200, w.Code)
	auth := func(r *http.Request) { r.Header.Set("Authorization", "Bearer fake-glpi-access") }
	api := "/api.php/v2/Assistance/Ticket"
	result(t, call(h, auth, "POST", api, map[string]any{"name": unsafeTitle, "content": unsafeDescription, "type": 1, "urgency": 3, "impact": 3, "priority": 3}), 201)
	return pageFixture{h, auth, "/front/ticket.form.php?id=4", "/front/ticket.form.php?id=99999", api + "/4", func(t *testing.T, value string) {
		result(t, call(h, auth, "POST", api+"/4/Timeline/Followup", map[string]any{"content": value, "is_private": false}), 201)
	}, []string{"4", "New"}}
}
func bluekingFixture(t *testing.T) pageFixture {
	h := blueking.New(42, "fake-page-password")
	auth := func(r *http.Request) {
		r.Header.Set("X-Bkapi-Authorization", `{"bk_app_code":"fake-blueking-app","bk_app_secret":"fake-page-password","bk_username":"demo"}`)
	}
	api := "/api/c/compapi/v2/itsm/"
	out := result(t, call(h, auth, "POST", api+"create_ticket/", map[string]any{"service_id": 7, "creator": "demo", "fields": []map[string]string{{"key": "title", "value": unsafeTitle}, {"key": "description", "value": unsafeDescription}, {"key": "priority", "value": "3"}}}), 200)["data"].(map[string]any)
	require.Equal(t, "http://mock/ticket/detail?id=204", out["ticket_url"])
	// BlueKing has operation logs, but no ticket.comment capability. Preserve only accepted actions.
	suspended := false
	return pageFixture{h, auth, "/ticket/detail?id=204", "/ticket/detail?id=99999", api + "get_ticket_info/?sn=SF-204", func(t *testing.T, value string) {
		action := "SUSPEND"
		if suspended {
			action = "UNSUSPEND"
		}
		suspended = !suspended
		result(t, call(h, auth, "POST", api+"operate_ticket/", map[string]string{"sn": "SF-204", "operator": "demo", "action_type": action, "action_message": value}), 200)
	}, []string{"SF-204", "request"}}
}

func TestDemoTicketPages(t *testing.T) {
	fixtures := map[string]func(*testing.T) pageFixture{
		"servicenow-incident": func(t *testing.T) pageFixture { return snFixture(t, "incident") },
		"servicenow-change":   func(t *testing.T) pageFixture { return snFixture(t, "change_request") },
		"servicenow-problem":  func(t *testing.T) pageFixture { return snFixture(t, "problem") },
		"jira-cloud":          func(t *testing.T) pageFixture { return jiraFixture(t, true) },
		"jira-dc":             func(t *testing.T) pageFixture { return jiraFixture(t, false) },
		"glpi":                glpiFixture, "blueking": bluekingFixture,
	}
	for name, setup := range fixtures {
		t.Run(name, func(t *testing.T) {
			f := setup(t)
			for i := 1; i <= 12; i++ {
				f.appendComment(t, fmt.Sprintf("entry-%02d %s", i, unsafeComment))
			}
			w := call(f.handler, nil, "GET", f.page, nil)
			require.Equal(t, 200, w.Code, w.Body.String())
			require.Contains(t, w.Header().Get("Content-Type"), "text/html")
			html := w.Body.String()
			for _, want := range append(f.want, "secfabric 演示 mock，非真实 ITSM", "not a real ITSM", "Alert &lt;script&gt;title()&lt;/script&gt;", "Evidence &lt;script&gt;description()&lt;/script&gt;", "Follow-up &lt;script&gt;comment()&lt;/script&gt;") {
				require.Contains(t, html, want)
			}
			require.NotContains(t, html, "<script>")
			require.NotContains(t, html, "fake-page-password")
			entries := 12
			if strings.HasPrefix(name, "servicenow-") {
				entries = 24
			}
			require.Len(t, regexp.MustCompile(`<time>[^<]+</time>`).FindAllString(html, -1), entries+2, "every entry and both ticket timestamps must be present")
			previous := -1
			for i := 1; i <= 12; i++ {
				pos := strings.Index(html, fmt.Sprintf("entry-%02d", i))
				require.Greater(t, pos, previous, "comments must be chronological")
				previous = pos
			}
			missing := call(f.handler, nil, "GET", f.missing, nil)
			require.Equal(t, 404, missing.Code)
			require.Contains(t, missing.Header().Get("Content-Type"), "text/html")
			for _, method := range []string{"GET", "POST", "PATCH", "DELETE", "HEAD"} {
				require.Equal(t, 401, call(f.handler, nil, method, f.api, nil).Code)
			}
			for _, method := range []string{"POST", "PATCH", "DELETE", "HEAD"} {
				require.Equal(t, 401, call(f.handler, nil, method, f.page, nil).Code)
			}
			path := strings.Split(f.page, "?")[0]
			for _, invalid := range []string{path + "/extra", path + "/", "/prefix" + path} {
				require.Equal(t, 401, call(f.handler, nil, "GET", invalid, nil).Code)
			}
			require.Equal(t, html, call(f.handler, nil, "GET", f.page, nil).Body.String(), "page reads must not mutate ticket state")
		})
	}
}
