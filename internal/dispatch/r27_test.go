package dispatch

import (
	"context"
	"encoding/json"
	wiremock "github.com/JimWen/secfabric/internal/executor/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/query"
	"maps"
	"path/filepath"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestR27AssignmentConstraintsFromPackages(t *testing.T) {
	cases := []struct {
		name                          string
		config                        map[string]any
		group, assignee, kind, result string
	}{
		{"servicenow-itsm", map[string]any{"table": "incident"}, "Operations", "Analyst", "incident", "pass"},
		{"servicenow-itsm", map[string]any{"table": "problem"}, "", "", "problem", "reject"},
		{"servicenow-itsm", map[string]any{"table": "problem"}, "", "${asset.owner}", "problem", "warn"},
		{"jira-cloud-v3", map[string]any{"assignment_group_field": ""}, "${asset.owner_group}", "", "incident", "reject"},
		{"jira-cloud-v3", map[string]any{"assignment_group_field": "customfield_10001"}, "${asset.owner_group}", "account", "incident", "pass"},
		{"jira-dc-v2", map[string]any{"assignment_group_field": ""}, "", "analyst", "incident", "pass"},
		{"jira-dc-v2", map[string]any{"assignment_group_field": ""}, "Operations", "", "incident", "reject"},
		{"itop-itsm-v3", map[string]any{"ticket_class": "Incident"}, "12", "34", "incident", "pass"},
		{"itop-itsm-v3", map[string]any{"ticket_class": "Incident"}, "Ops", "34", "incident", "reject"},
		{"itop-itsm-v3", map[string]any{"ticket_class": "Incident"}, "12", "", "incident", "reject"},
		{"itop-itsm-v3", map[string]any{"ticket_class": "Incident"}, "${asset.owner_group}", "${asset.owner}", "incident", "warn"},
		{"itop-itsm-v3", map[string]any{"ticket_class": "Incident"}, "", "", "incident", "pass"},
		{"glpi-v11", map[string]any{}, "Operations", "", "incident", "reject"},
		{"glpi-v11", map[string]any{}, "", "${asset.owner}", "incident", "reject"},
		{"zentao-v1", map[string]any{"resource": "bugs"}, "", "analyst", "task", "reject"},
		{"blueking-itsm", map[string]any{"ticket_type": "change"}, "${asset.owner_group}", "", "change", "reject"},
	}
	root := filepath.Dir(filepath.Dir(testutil.PackagePath(t)))
	for _, tc := range cases {
		t.Run(tc.name+"/"+tc.result+"/"+tc.group+tc.assignee, func(t *testing.T) {
			f := newEngineFixture(t, testutil.Setup(t))
			pkg, report := pkgspec.Load(filepath.Join(root, "itsm", tc.name))
			require.Empty(t, report.Errors)
			var fixture pkgspec.TestCase
			for _, c := range pkg.Cases {
				if c.Capability == "ticket.create" && c.Expect.Success {
					fixture = c
					break
				}
			}
			require.NotEmpty(t, fixture.Name)
			server := wiremock.New(fixture.Mock)
			t.Cleanup(server.Close)
			config := maps.Clone(fixture.Config)
			maps.Copy(config, tc.config)
			config["base_url"] = server.URL

			installed, err := registry.New(f.DB, f.Auth, true).Import(f.Context, filepath.Join(root, "itsm", tc.name))
			require.NoError(t, err)
			require.NoError(t, f.DB.Model(&model.Device{}).Where("id = ?", f.rule.Target.DeviceIDs[0]).Updates(map[string]any{"package_name": tc.name, "package_version": installed.Package.Version, "config": metastore.JSON(config)}).Error)
			rule := f.rule
			rule.TicketType = tc.kind
			rule.Template.AssignmentGroup = tc.group
			rule.Template.Assignee = tc.assignee
			rule.CMDB = query.Selector{}
			rule.Template.Title = "Assignment test"
			rule.Template.Description = "Dispatch test"
			saved, err := f.service.SaveRule(f.Context, rule.ID, rule)
			if tc.result == "reject" {
				var safe *auth.Error
				require.ErrorAs(t, err, &safe)
				require.Equal(t, 400, safe.Status)
				require.Contains(t, safe.Message, "Dispatch ITSM")
				require.Contains(t, safe.Message, "ITSM")
				require.NoError(t, f.DB.Model(&model.DispatchRule{}).Where("id = ?", rule.ID).Update("config", metastore.JSON(rule)).Error)
				_, err = f.service.Preview(f.Context, event(1))
				require.ErrorAs(t, err, &safe)
				require.Equal(t, 400, safe.Status)
				require.Empty(t, server.Requests())
				return
			}
			require.NoError(t, err)
			var dto map[string]any
			require.NoError(t, json.Unmarshal([]byte(metastore.JSON(saved)), &dto))
			if tc.result == "warn" {
				require.NotEmpty(t, dto["warnings"])
			} else {
				require.Empty(t, dto["warnings"])
				_, err = f.service.Preview(f.Context, event(1))
				require.NoError(t, err)
			}
		})
	}
}

func TestR27CanceledLinkageAndRecovery(t *testing.T) { testR27CanceledLinkage(t, testutil.Setup(t)) }
func TestPostgresR27CanceledLinkageAndRecovery(t *testing.T) {
	testR27CanceledLinkage(t, testutil.Postgres(t))
}
func testR27CanceledLinkage(t *testing.T, m testutil.Metadata) {
	f := newLinkageFixture(t, m)
	require.NoError(t, f.DB.Model(&model.User{}).Where("username = ?", "admin").Update("display_name", "撤回操作员").Error)
	c, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	require.Len(t, f.records(t, c.ID), 1)
	// A restart after cancellation must deliver the durable timeline once.
	f.c.SetLifecycleHook(nil)
	c, err = f.c.Cancel(f.Context, c.ID, "演练结束，撤回处置")
	require.NoError(t, err)
	require.Equal(t, "canceled", c.Status)
	restarted := New(f.DB, f.Auth, f.s.query, f.c, Options{})
	require.NoError(t, restarted.ReplayChanges(context.Background()))
	require.NoError(t, f.s.OnChange(context.Background(), c.ID))
	require.NoError(t, f.s.ReplayChanges(context.Background()))
	rows := f.records(t, c.ID)
	require.Len(t, rows, 2)
	require.Equal(t, "canceled", rows[1].EventStatus)
	require.Equal(t, "commented", rows[1].Result)
	f.mu.Lock()
	defer f.mu.Unlock()
	require.Len(t, f.writes, 2)
	comment := f.writes[1]["work_notes"]
	require.Contains(t, comment, "已取消")
	require.Contains(t, comment, "撤回操作员")
	require.Contains(t, comment, "撤回备注：演练结束，撤回处置")
	require.NotContains(t, f.writes[1], "state", "cancellation only appends a comment")
	for _, event := range c.Timeline {
		if event.Status == "canceled" {
			require.Contains(t, comment, event.At.In(time.Local).Format("2006-01-02 15:04:05 MST"))
			require.Contains(t, comment, event.At.Format(time.RFC3339Nano))
		}
	}
	records, err := f.s.ListRecords(f.Context, 1, 20, RecordFilter{SourceChangeID: c.ID})
	require.NoError(t, err)
	require.Contains(t, metastore.JSON(records), "已取消")
}

func TestR27PreviewConfigChangeAndRuntimeFailure(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	root := filepath.Dir(filepath.Dir(testutil.PackagePath(t)))
	imported, err := registry.New(f.DB, f.Auth, true).Import(f.Context, filepath.Join(root, "itsm", "jira-cloud-v3"))
	require.NoError(t, err)
	pkg, report := pkgspec.Load(filepath.Join(root, "itsm", "jira-cloud-v3"))
	require.Empty(t, report.Errors)
	var fixture pkgspec.TestCase
	for _, c := range pkg.Cases {
		if c.Capability == "ticket.create" && c.Expect.Success {
			fixture = c
			break
		}
	}
	server := wiremock.New(fixture.Mock)
	t.Cleanup(server.Close)
	config := maps.Clone(fixture.Config)
	config["base_url"] = server.URL
	config["assignment_group_field"] = "customfield_10001"
	require.NoError(t, f.DB.Model(&model.Device{}).Where("id = ?", f.rule.Target.DeviceIDs[0]).Updates(map[string]any{"package_name": "jira-cloud-v3", "package_version": imported.Package.Version, "config": metastore.JSON(config)}).Error)
	rule := f.rule
	rule.Template.AssignmentGroup = "Operations"
	_, err = f.service.SaveRule(f.Context, rule.ID, rule)
	require.NoError(t, err)
	_, err = f.service.Preview(f.Context, event(1))
	require.NoError(t, err)
	config["assignment_group_field"] = ""
	require.NoError(t, f.DB.Model(&model.Device{}).Where("id = ?", f.rule.Target.DeviceIDs[0]).Update("config", metastore.JSON(config)).Error)
	_, err = f.service.Preview(f.Context, event(1))
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, 400, safe.Status)
	out, err := f.service.Execute(f.Context, event(1))
	require.NoError(t, err)
	require.Equal(t, "failed", out.Matches[0].Result)
	require.Equal(t, "SF_PRECHECK_FAILED", out.Matches[0].FailureCode)
	require.NotEmpty(t, out.Matches[0].FailureMessage)
	require.Empty(t, server.Requests())
}

func TestR27UnknownConstraintsNeverGuessSupport(t *testing.T) {
	binding := pkgspec.Binding{Precheck: []pkgspec.Precheck{{Expr: "!has(cap.assignment_group) || !has(cap.assignee) || cap.assignment_group == '' || cap.assignee == ''", Message: "Only one assignment field"}}}
	support, err := assignmentSupport(context.Background(), binding, map[string]any{}, "incident")
	require.NoError(t, err)
	require.Equal(t, "constrained", support["assignment_group"].Status)
	require.Equal(t, "constrained", support["assignee"].Status)
	binding.Precheck = []pkgspec.Precheck{{Expr: "!has(cap.assignment_group) || cap.assignment_group == '' || config['enabled']", Message: "Assignment disabled"}}
	support, err = assignmentSupport(context.Background(), binding, map[string]any{"enabled": false}, "incident")
	require.NoError(t, err)
	require.Equal(t, "unsupported", support["assignment_group"].Status)
}

func TestR27CanceledImmediateNotificationWithoutNote(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	c, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	_, err = f.c.Cancel(f.Context, c.ID, "")
	require.NoError(t, err)
	rows := f.records(t, c.ID)
	require.Len(t, rows, 2)
	require.Equal(t, "canceled", rows[1].EventStatus)
	f.mu.Lock()
	defer f.mu.Unlock()
	require.Contains(t, f.writes[1]["work_notes"], "已取消")
	require.NotContains(t, f.writes[1]["work_notes"], "撤回备注")
}

func TestR27AssignmentSupportDoesNotAssumeOtherInputsAreAbsent(t *testing.T) {
	binding := pkgspec.Binding{Precheck: []pkgspec.Precheck{{Expr: "!has(cap.assignment_group) || has(cap.category)", Message: "Category required for assignment"}}}
	support, err := assignmentSupport(context.Background(), binding, map[string]any{}, "incident")
	require.NoError(t, err)
	require.Equal(t, "constrained", support["assignment_group"].Status)
	rule := testRule()
	rule.Template.AssignmentGroup = "team"
	rule.Template.Category = "category"
	warnings, err := checkAssignment(context.Background(), model.Device{ID: 1, Name: "Synthetic desk"}, binding, map[string]any{}, rule, nil)
	require.NoError(t, err)
	require.Empty(t, warnings)
}
