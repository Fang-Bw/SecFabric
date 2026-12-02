package servicenow

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPagesKeepJournalsInTheirOwnTable(t *testing.T) {
	h := New(42, "fake-password")
	const id = "00000000000000000000000000000001"
	for _, table := range []string{"incident", "change_request", "problem"} {
		r := httptest.NewRequest("PATCH", "http://mock/api/now/v1/table/"+table+"/"+id+"?sysparm_display_value=false&sysparm_exclude_reference_link=true", strings.NewReader(`{"comments":"`+table+`-only-comment"}`))
		r.SetBasicAuth("demo", "fake-password")
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		require.Equal(t, 200, w.Code, w.Body.String())
	}
	for _, table := range []string{"incident", "change_request", "problem"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "http://mock/"+table+".do?sys_id="+id, nil))
		require.Equal(t, 200, w.Code)
		require.Contains(t, w.Body.String(), table+"-only-comment")
		require.Equal(t, 1, strings.Count(w.Body.String(), "-only-comment"), "seeded tables share synthetic IDs, but must not share journals")
	}
}
