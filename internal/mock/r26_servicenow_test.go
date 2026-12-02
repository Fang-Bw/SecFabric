package mock_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/stretchr/testify/require"
)

func TestR26ServiceNowDisplayAssignmentLifecycle(t *testing.T) {
	for _, names := range []bool{true, false} {
		name := "mixed name and sys_id"
		if names {
			name = "both display names"
		}
		t.Run(name, func(t *testing.T) {
			e, d := serviceNowDevice(t, "incident")
			r := runner.New(e)
			ctx := context.Background()
			assignee := "00000000000000000000000000000012"
			if names {
				assignee = "Example Analyst"
			}
			created, err := r.Apply(ctx, d, "ticket.create", map[string]any{"title": "Display assignment", "description": "Investigate endpoint", "type": "incident", "priority": "p2", "reason": "security investigation", "assignment_group": "Example Operations", "assignee": assignee}, nil)
			require.NoError(t, err)
			require.True(t, created.Verified)
			id := created.Output.(map[string]any)["ticket_id"]
			read := func() map[string]any {
				got, err := r.Execute(ctx, d, "ticket.read", map[string]any{"ticket_id": id}, 0)
				require.NoError(t, err)
				return got.Data.(map[string]any)
			}
			require.Equal(t, "00000000000000000000000000000011", read()["assignment_group"])
			require.Equal(t, "00000000000000000000000000000012", read()["assignee"])
			updated, err := r.Apply(ctx, d, "ticket.update", map[string]any{"ticket_id": id, "assignment_group": "Synthetic Operations", "assignee": "Synthetic Owner", "reason": "assign investigation"}, nil)
			require.NoError(t, err)
			require.True(t, updated.Verified)
			require.Equal(t, "00000000000000000000000000000014", read()["assignment_group"])
			require.Equal(t, "00000000000000000000000000000015", read()["assignee"])
			_, err = r.Rollback(ctx, d, "ticket.update", updated, nil)
			require.NoError(t, err)
			require.Equal(t, "00000000000000000000000000000011", read()["assignment_group"])
			require.Equal(t, "00000000000000000000000000000012", read()["assignee"])
			_, err = r.Rollback(ctx, d, "ticket.create", created, nil)
			require.NoError(t, err)
			require.Equal(t, "canceled", read()["status"])
		})
	}
}

func TestR26ServiceNowStrictDisplayValueInput(t *testing.T) {
	for _, display := range []string{"true", "false"} {
		t.Run(display, func(t *testing.T) {
			h, err := mock.New("itsm/servicenow-itsm", mock.Options{Seed: 42, Credential: "fake-servicenow-password"})
			require.NoError(t, err)
			req := httptest.NewRequest(http.MethodPost, "http://mock/api/now/v1/table/incident?sysparm_display_value=false&sysparm_exclude_reference_link=true&sysparm_input_display_value="+display, strings.NewReader(`{"short_description":"Display assignment","description":"Investigate endpoint","impact":"2","urgency":"2","assignment_group":"Example Operations","assigned_to":"Example Analyst"}`))
			req.SetBasicAuth("demo", "fake-servicenow-password")
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if display == "false" {
				require.Equal(t, 400, rec.Code)
				return
			}
			require.Equal(t, 201, rec.Code, rec.Body.String())
			var got struct {
				Result map[string]string `json:"result"`
			}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
			require.Equal(t, "00000000000000000000000000000011", got.Result["assignment_group"])
			require.Equal(t, "00000000000000000000000000000012", got.Result["assigned_to"])
		})
	}
}

func TestR26ServiceNowUnknownOrAmbiguousAssignmentDoesNotWrite(t *testing.T) {
	for _, ambiguous := range []bool{false, true} {
		name := "unknown"
		if ambiguous {
			name = "ambiguous"
		}
		t.Run(name, func(t *testing.T) {
			e, d := serviceNowDevice(t, "incident")
			writes := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if req.Method != http.MethodGet {
					writes++
				}
				if !ambiguous {
					w.WriteHeader(http.StatusNotFound)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"result":[{"sys_id":"00000000000000000000000000000011","name":"Unresolved Operations"},{"sys_id":"00000000000000000000000000000014","name":"Unresolved Operations"}]}`))
			}))
			defer server.Close()
			d.Config["base_url"] = server.URL
			state, err := runner.New(e).Apply(context.Background(), d, "ticket.create", map[string]any{"title": "Unresolved assignment", "description": "Investigate endpoint", "priority": "p2", "type": "incident", "reason": "security investigation", "assignment_group": "Unresolved Operations"}, nil)
			require.Error(t, err)
			require.Equal(t, "failed", state.Status)
			require.False(t, state.Drift)
			require.False(t, state.Applied)
			require.Empty(t, state.RollbackSteps)
			require.Zero(t, writes)
		})
	}
}
