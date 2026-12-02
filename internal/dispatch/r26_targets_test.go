package dispatch

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestR26EnrichmentHostnameFallbackAndEmpty(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	req := event(1)
	req.Event["host_ip"] = "192.0.2.200"
	req.Event["host_name"] = "synthetic-server"
	out, err := f.service.Execute(f.Context, req)
	require.NoError(t, err)
	require.Equal(t, "hostname", out.Matches[0].EnrichmentMethod)
	require.Empty(t, out.Matches[0].EnrichmentError)
	records, err := f.service.ListRecords(f.Context, 1, 20)
	require.NoError(t, err)
	require.Equal(t, "hostname", records.Items[0].EnrichmentMethod)
	req.Event["host_name"] = "unmatched-host"
	out, err = f.service.Preview(f.Context, req)
	require.NoError(t, err)
	require.Equal(t, "SF_ASSET_LOOKUP_EMPTY", out.Matches[0].EnrichmentError)
	require.Empty(t, out.Matches[0].EnrichmentMethod)
}
func TestR26FailedDispatchCanRetrySameDedupWithNewRequest(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	f.ticketFailed.Store(true)
	for i := 0; i < 4; i++ {
		out, err := f.service.Execute(f.Context, event(i))
		require.NoError(t, err)
		require.Equal(t, "failed", out.Matches[0].Result)
		require.Equal(t, "SF_UPSTREAM_HTTP", out.Matches[0].FailureCode)
	}
	f.ticketFailed.Store(false)
	out, err := f.service.Execute(f.Context, event(10))
	require.NoError(t, err)
	require.Equal(t, "created", out.Matches[0].Result)
	out, err = f.service.Execute(f.Context, event(11))
	require.NoError(t, err)
	require.Equal(t, "commented", out.Matches[0].Result)
	out, err = f.service.Execute(f.Context, event(12))
	require.NoError(t, err)
	require.Equal(t, "suppressed", out.Matches[0].Result)
}
func TestR26PreviewRevalidatesChangedTargetAndRejectsCMDB(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	r := f.rule
	r.Target = r.CMDB
	_, err := f.service.SaveRule(f.Context, r.ID, r)
	require.Error(t, err)
	require.NoError(t, f.DB.Model(&model.Device{}).Where("id = ?", f.rule.Target.DeviceIDs[0]).Update("config", `{"base_url":"http://invalid.example.test","table":"change_request","username":"demo"}`).Error)
	_, err = f.service.Preview(f.Context, event(1))
	require.Error(t, err)
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_CAPABILITY_UNSUPPORTED", safe.Code)
	require.Zero(t, f.writes.Load())
}
func TestR26TargetTypesComeFromAllInstalledPackageConstraints(t *testing.T) {
	root := filepath.Dir(filepath.Dir(testutil.PackagePath(t)))
	cases := []struct {
		name   string
		config map[string]any
		want   []string
	}{
		{"servicenow-itsm", map[string]any{"table": "incident"}, []string{"incident"}},
		{"servicenow-itsm", map[string]any{"table": "change_request"}, []string{"change"}},
		{"servicenow-itsm", map[string]any{"table": "problem"}, []string{"problem"}},
		{"itop-itsm-v3", map[string]any{"ticket_class": "UserRequest"}, []string{"service_request"}},
		{"blueking-itsm", map[string]any{"ticket_type": "change"}, []string{"change"}},
		{"glpi-v11", map[string]any{}, []string{"incident", "service_request"}},
		{"zentao-v1", map[string]any{"resource": "bugs"}, []string{"task"}},
		{"jira-cloud-v3", map[string]any{}, ticketTypes},
		{"jira-dc-v2", map[string]any{}, ticketTypes},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pkg, report := pkgspec.Load(filepath.Join(root, "itsm", tc.name))
			require.Empty(t, report.Errors)
			for _, binding := range pkg.Bindings {
				if binding.Capability == "ticket.create" {
					actual, err := supportedTicketTypes(context.Background(), binding, tc.config)
					require.NoError(t, err)
					require.Equal(t, tc.want, actual)
				}
			}
		})
	}
}
func TestR26TypeConstraintUsesSyntaxAndSkipsOtherInputs(t *testing.T) {
	for _, source := range []string{"cap.type == config.type", "cap['type'] in ['incident','change']"} {
		require.True(t, typeConstraint(source), source)
	}
	for _, source := range []string{"cap.assignee != ''", "'cap.type' != ''", "cap.type == 'problem' && has(cap.assignee)", "cap.type == steps.read.type"} {
		require.False(t, typeConstraint(source), source)
	}
}
func TestR26TargetMetadataAndRecordFiltersPreserveScope(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	targets, err := f.service.ListTargets(f.Context, 1, 20)
	require.NoError(t, err)
	require.Len(t, targets.Items, 2)
	require.Equal(t, []string{"incident"}, targets.Items[0].TicketTypes)
	require.Contains(t, targets.Items[1].Capabilities, "asset.lookup")
	require.NotContains(t, jsonView(t, targets), "fake-dispatch-password")
	token, err := f.Auth.CreateToken(f.Context, auth.CreateTokenInput{Name: "fake-scoped-reader", Scopes: []string{rbac.DispatchRead}, Selector: `{"labels":{"zone":["response"]}}`})
	require.NoError(t, err)
	principal, err := f.Auth.AuthenticateToken(context.Background(), token.Secret)
	require.NoError(t, err)
	ctx := rbac.WithPrincipal(context.Background(), principal)
	targets, err = f.service.ListTargets(ctx, 1, 20)
	require.NoError(t, err)
	require.Len(t, targets.Items, 1)
	for i, result := range []string{"created", "failed", "blocked"} {
		now := f.now.Add(time.Duration(i) * time.Minute)
		require.NoError(t, f.DB.Create(&model.DispatchRecord{RuleID: f.rule.ID, DeviceID: f.rule.Target.DeviceIDs[0], RequestKey: result, DedupKey: result, SourceChangeID: 40, ChangeID: int64(10 + i), Result: result, WindowStartedAt: now, CreatedAt: now, UpdatedAt: now}).Error)
	}
	filtered, err := f.service.ListRecords(ctx, 1, 20, RecordFilter{RuleID: f.rule.ID, SourceChangeID: 40, ChangeID: 11, Result: "failed", From: f.now.Format(time.RFC3339Nano), To: f.now.Add(5 * time.Minute).Format(time.RFC3339Nano)})
	require.NoError(t, err)
	require.Len(t, filtered.Items, 1)
	require.Equal(t, "failed", filtered.Items[0].Result)
	filtered, err = f.service.ListRecords(ctx, 1, 20, RecordFilter{SourceChangeID: 41})
	require.NoError(t, err)
	require.Empty(t, filtered.Items)
	rules, err := f.service.ListRules(ctx, 1, 20)
	require.NoError(t, err)
	require.EqualValues(t, 3, rules.Items[0].Hits24h)
	require.EqualValues(t, 2, rules.Items[0].Failures24h)
	r := f.rule
	r.Target = query.Selector{DeviceIDs: f.rule.CMDB.DeviceIDs}
	payload, _ := json.Marshal(r)
	require.NoError(t, f.DB.Model(&model.DispatchRule{}).Where("id = ?", r.ID).Update("config", string(payload)).Error)
	rules, err = f.service.ListRules(ctx, 1, 20)
	require.NoError(t, err)
	require.Empty(t, rules.Items[0].TargetDevices)
}

func TestR26StaticTypeConstraintsRespectConfigAndConjunction(t *testing.T) {
	binding := pkgspec.Binding{Precheck: []pkgspec.Precheck{{Expr: "cap.type == config.kind && has(cap.assignee)"}, {Expr: "config.enabled"}}}
	actual, err := supportedTicketTypes(context.Background(), binding, map[string]any{"kind": "incident", "enabled": true})
	require.NoError(t, err)
	require.Equal(t, []string{"incident"}, actual)
	actual, err = supportedTicketTypes(context.Background(), binding, map[string]any{"kind": "incident", "enabled": false})
	require.NoError(t, err)
	require.Empty(t, actual)
}
