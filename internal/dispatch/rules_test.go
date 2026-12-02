package dispatch

import (
	"context"
	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func storageRule(name string) Rule {
	return Rule{Name: name, Enabled: true, Type: "event", Kind: "event", Target: query.Selector{DeviceIDs: []int64{1}}, TicketType: "incident", Template: Template{Title: "Event ${host_ip}", Description: "${host_ip}", Priority: "p3"}, DedupKeyTemplate: "${host_ip}", WindowSeconds: 3600, WindowLimit: 3, SuppressionSeconds: 60}
}
func TestRulesReorderExactSetAndAudit(t *testing.T) {
	fixture := newEngineFixture(t, testutil.Setup(t))
	f := fixture.Metadata
	s := fixture.service
	first := fixture.rule
	second, err := s.SaveRule(f.Context, 0, storageRule("Second"))
	require.NoError(t, err)
	require.Error(t, s.Reorder(f.Context, []int64{first.ID}))
	require.Error(t, s.Reorder(f.Context, []int64{first.ID, first.ID}))
	require.Error(t, s.Reorder(f.Context, []int64{first.ID, 9999}))
	require.NoError(t, s.Reorder(f.Context, []int64{second.ID, first.ID}))
	got, err := s.ListRules(f.Context, 1, 20)
	require.NoError(t, err)
	require.Equal(t, []int64{second.ID, first.ID}, []int64{got.Items[0].ID, got.Items[1].ID})
	require.Equal(t, []int{0, 1}, []int{got.Items[0].Order, got.Items[1].Order})
	first.Enabled = false
	updated, err := s.SaveRule(f.Context, first.ID, first)
	require.NoError(t, err)
	require.False(t, updated.Enabled)
	require.NoError(t, s.DeleteRule(f.Context, first.ID))
	_, err = s.GetRule(f.Context, first.ID)
	require.Error(t, err)
	var actions []string
	require.NoError(t, f.DB.Model(&model.AuditLog{}).Where("resource_kind = ?", "dispatch_rule").Order("id").Pluck("action", &actions).Error)
	require.Equal(t, []string{"dispatch.rule.created", "dispatch.rule.created", "dispatch.rule.reordered", "dispatch.rule.updated", "dispatch.rule.deleted"}, actions)
}
func TestDispatchRecordReadUsesCurrentTokenScopeAndRevocation(t *testing.T) {
	f := testutil.Setup(t)
	s := New(f.DB, f.Auth, nil, nil, Options{})
	require.NoError(t, f.DB.Create(&model.PackageRecord{Name: "fake", Version: "1.0.0", Digest: "fake-digest", ImportedBy: 1}).Error)
	for id, zone := range map[int64]string{1: "east", 2: "west"} {
		require.NoError(t, f.DB.Create(&model.Device{ID: id, Name: zone, PackageName: "fake", PackageVersion: "1.0.0", Labels: `{"zone":"` + zone + `"}`, SecretCipher: []byte{}, SecretKeyID: "fake", CreatedBy: 1}).Error)
		require.NoError(t, f.DB.Create(&model.DispatchRecord{RuleID: 1, DedupKey: zone, RequestKey: zone, ActorKind: "session", ActorID: 1, ActorUserID: 1, DeviceID: id, TicketID: zone, Result: "created", WindowStartedAt: time.Now()}).Error)
	}
	token, err := f.Auth.CreateToken(f.Context, auth.CreateTokenInput{Name: "record-reader", Scopes: []string{rbac.DispatchRead}, Selector: `{"labels":{"zone":["east"]}}`})
	require.NoError(t, err)
	principal, err := f.Auth.AuthenticateToken(context.Background(), token.Secret)
	require.NoError(t, err)
	ctx := rbac.WithPrincipal(context.Background(), principal)
	records, err := s.ListRecords(ctx, 1, 20)
	require.NoError(t, err)
	require.Equal(t, 1, records.Total)
	require.Equal(t, "east", records.Items[0].TicketID)
	_, err = s.SaveRule(ctx, 0, storageRule("Denied"))
	require.Error(t, err)
	require.NoError(t, f.DB.Model(&model.APIToken{}).Where("id = ?", principal.TokenID).Update("revoked_at", time.Now()).Error)
	_, err = s.ListRecords(ctx, 1, 20)
	require.Error(t, err)
}

func TestScopedUserCannotModifyDeleteOrReorderOutOfScopeRules(t *testing.T) {
	fixture := newEngineFixture(t, testutil.Setup(t))
	f := fixture.Metadata
	s := fixture.service
	// Label the fixture ITSM device as env=prod and create a second device in env=staging.
	var prod model.Device
	require.NoError(t, f.DB.First(&prod, fixture.rule.Target.DeviceIDs[0]).Error)
	require.NoError(t, f.DB.Model(&model.Device{}).Where("id = ?", prod.ID).Update("labels", `{"env":"prod"}`).Error)
	staging := prod
	staging.ID = 0
	staging.Name = "staging-itsm"
	staging.Labels = `{"env":"staging"}`
	require.NoError(t, f.DB.Create(&staging).Error)

	prodRule := fixture.rule
	token, err := f.Auth.CreateToken(f.Context, auth.CreateTokenInput{
		Name:     "staging-writer",
		Scopes:   []string{rbac.DispatchRead, rbac.DispatchWrite},
		Selector: `{"labels":{"env":["staging"]}}`,
	})
	require.NoError(t, err)
	principal, err := f.Auth.AuthenticateToken(context.Background(), token.Secret)
	require.NoError(t, err)
	scopedCtx := rbac.WithPrincipal(context.Background(), principal)

	// Cannot update or delete the prod rule, nor reorder globally.
	hijack := prodRule
	hijack.Target = query.Selector{DeviceIDs: []int64{staging.ID}}
	_, err = s.SaveRule(scopedCtx, prodRule.ID, hijack)
	require.Error(t, err)
	require.Error(t, s.DeleteRule(scopedCtx, prodRule.ID))
	require.Error(t, s.Reorder(scopedCtx, []int64{prodRule.ID}))

	// Cannot reference out-of-scope CMDB either.
	badCMDB := storageRule("BadCMDB")
	badCMDB.Target = query.Selector{DeviceIDs: []int64{staging.ID}}
	badCMDB.CMDB = query.Selector{DeviceIDs: []int64{prod.ID}}
	_, err = s.SaveRule(scopedCtx, 0, badCMDB)
	require.Error(t, err)

	// Can create, update, and delete a rule targeting only staging devices.
	stagingRule := storageRule("Staging")
	stagingRule.Target = query.Selector{DeviceIDs: []int64{staging.ID}}
	created, err := s.SaveRule(scopedCtx, 0, stagingRule)
	require.NoError(t, err)
	created.Enabled = false
	_, err = s.SaveRule(scopedCtx, created.ID, created)
	require.NoError(t, err)
	require.NoError(t, s.DeleteRule(scopedCtx, created.ID))
}
