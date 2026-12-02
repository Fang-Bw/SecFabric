package change_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func collaborationFixture(t *testing.T, m testutil.Metadata) *fixture {
	t.Helper()
	f := setup(t, m)
	dir := testutil.PackageCopy(t, func(files map[string][]byte) {
		files["package.yaml"] = bytes.Replace(files["package.yaml"], []byte("version: "+testutil.PackageVersion(t)), []byte("version: 2.0.0"), 1)
		files["capabilities.yaml"] = append(files["capabilities.yaml"], []byte(`
  - capability: ticket.comment
    irreversible: {zh: 评论不可撤销, en: Comments cannot be undone}
    steps: [{id: comment, operation: system.info}]
    verify: {operation: system.info, assert: 'result.data.version != ""'}
    output: {comment_id: fake-comment-id}
`)...)
	})
	_, err := registry.New(f.DB, f.Auth, true).Import(f.Context, dir)
	require.NoError(t, err)
	_, err = f.devices.Switch(f.Context, f.id, device.SwitchInput{PackageName: "demo-firewall", PackageVersion: "2.0.0"})
	require.NoError(t, err)
	return f
}

func commentRequest(id int64) change.Request {
	return change.Request{Capability: "ticket.comment", Selector: query.Selector{DeviceIDs: []int64{id}}, Input: map[string]any{"ticket_id": "opaque-ticket-id", "body": "Investigate 127.0.0.1 and 0.0.0.0/0", "visibility": "internal"}, Reason: "record investigation"}
}

func TestR22aCollaborationGovernance(t *testing.T) {
	exerciseCollaboration(t, testutil.Setup(t))
}

func TestPostgresR22aCollaborationGovernance(t *testing.T) {
	exerciseCollaboration(t, testutil.Postgres(t))
}

func exerciseCollaboration(t *testing.T, m testutil.Metadata) {
	f := collaborationFixture(t, m)
	// Only the durable outbox is exercised; no delivery worker or network sink runs.
	hook := model.Webhook{Name: "collaboration events", URL: "https://webhook.invalid/events", Events: `["change.created","change.succeeded"]`, SecretCipher: []byte("fake-encrypted-secret"), SecretKeyID: "fake-key", Enabled: true, CreatedAt: f.now}
	require.NoError(t, f.DB.Create(&hook).Error)
	_, err := f.s.SaveProtected(f.Context, 0, change.ProtectedInput{Kind: "cidr", Value: "127.0.0.0/8", Reason: "protected loopback"})
	require.NoError(t, err)
	r := commentRequest(f.id)
	r.DryRun = true
	preview, err := f.s.Create(f.Context, r)
	require.NoError(t, err)
	require.Equal(t, "L1", preview.Risk)
	require.Empty(t, preview.TTL)
	require.Nil(t, preview.ExpireAt)
	require.Empty(t, preview.TargetValues)
	require.NotContains(t, preview.Guards, "target")
	require.NotContains(t, preview.Guards, "protection")
	require.NotContains(t, preview.Guards, "ttl")
	require.Contains(t, preview.Guards, "rate")
	require.NotEmpty(t, preview.Plan[0].Irreversible)
	require.Empty(t, preview.Plan[0].RiskReasons)
	r.DryRun = false
	created, err := f.s.Create(f.Context, r)
	require.NoError(t, err)
	require.Equal(t, "succeeded", created.Status, "%+v", created.Targets)
	require.Equal(t, "L1", created.Risk)
	require.True(t, created.Targets[0].Verified)
	require.NotContains(t, created.Input, "ttl")
	require.Nil(t, created.ExpireAt)
	require.NotContains(t, created.Guards, "ttl")
	duplicate, err := f.s.Create(f.Context, r)
	require.NoError(t, err)
	require.Equal(t, created.ID, duplicate.ID)
	require.True(t, duplicate.Idempotent)
	_, err = f.s.Rollback(f.Context, created.ID, "attempt unavailable rollback", false)
	require.Error(t, err)
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_ROLLBACK_UNAVAILABLE", safe.Code)
	f.now = f.now.Add(72 * time.Hour)
	require.NoError(t, f.s.RunOnce(context.Background()))
	got, err := f.s.Get(f.Context, created.ID)
	require.NoError(t, err)
	require.Equal(t, "succeeded", got.Status)
	var events int64
	require.NoError(t, f.DB.Table("sf_audit_log").Where("action = ?", "change.succeeded").Count(&events).Error)
	require.Positive(t, events)
	var deliveries []model.WebhookDelivery
	require.NoError(t, f.DB.Where("webhook_id = ?", hook.ID).Order("id").Find(&deliveries).Error)
	require.Len(t, deliveries, 2, "dry-run and idempotent replay must not enqueue duplicate notifications")
	require.Equal(t, "change.created", deliveries[0].Event)
	require.Equal(t, "change.succeeded", deliveries[1].Event)
	for _, delivery := range deliveries {
		require.Equal(t, "pending", delivery.Status)
		require.Contains(t, delivery.Payload, `"capability":"ticket.comment"`)
		require.NotContains(t, delivery.Payload, "fake-encrypted-secret")
	}
}

func TestR22aCollaborationStillEnforcesReasonRateBatchAndTTLBoundary(t *testing.T) {
	f := collaborationFixture(t, testutil.Setup(t))
	for _, tc := range []struct {
		name, code string
		modify     func(*change.Request)
	}{
		{"short reason", "SF_GUARD_REASON", func(r *change.Request) { r.Reason = "x" }},
		{"top level ttl", "SF_GUARD_TTL", func(r *change.Request) { r.TTL = "1h" }},
		{"input ttl", "SF_GUARD_TTL", func(r *change.Request) { r.Input["ttl"] = "1h" }},
		{"invalid input", "SF_INPUT_INVALID", func(r *change.Request) { delete(r.Input, "body") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := commentRequest(f.id)
			tc.modify(&r)
			_, err := f.s.Create(f.Context, r)
			var safe *auth.Error
			require.ErrorAs(t, err, &safe)
			require.Equal(t, tc.code, safe.Code)
		})
	}
	settings := change.DefaultSettings()
	settings.RateLimit = 1
	settings.BatchThreshold = 1
	require.NoError(t, f.s.UpdateSettings(f.Context, settings))
	var row model.Device
	require.NoError(t, f.DB.First(&row, f.id).Error)
	second, err := f.devices.Create(f.Context, device.WriteInput{Name: "second collaboration target", PackageName: row.PackageName, PackageVersion: row.PackageVersion, Config: map[string]any{"base_url": decodeConfig(row.Config), "username": "demo"}, Secrets: map[string]any{"password": "fake-device-password"}})
	require.NoError(t, err)
	r := commentRequest(f.id)
	r.Selector.DeviceIDs = append(r.Selector.DeviceIDs, second.ID)
	created, err := f.s.Create(f.Context, r)
	require.NoError(t, err)
	require.Equal(t, "pending_approval", created.Status)
	require.Contains(t, created.Plan[0].RiskReasons, "batch_size")
	r.Input["body"] = "another investigation"
	_, err = f.s.Create(f.Context, r)
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_GUARD_RATE", safe.Code)
}
