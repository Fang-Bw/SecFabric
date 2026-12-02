package notification_test

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/egress"
	"github.com/JimWen/secfabric/internal/notification"
	"github.com/JimWen/secfabric/internal/secret"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestSignedWebhookRetriesAndKeepsSecretWriteOnly(t *testing.T) {
	f := testutil.Setup(t)
	key, e := secret.New(bytes.Repeat([]byte{9}, 32))
	require.NoError(t, e)
	now := time.Now().UTC()
	svc := notification.New(f.DB, f.Auth, key, func() time.Time { return now })
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		body, e := io.ReadAll(r.Body)
		require.NoError(t, e)
		mac := hmac.New(sha256.New, []byte("fake-webhook-secret"))
		_, _ = mac.Write(body)
		require.Equal(t, "sha256="+hex.EncodeToString(mac.Sum(nil)), r.Header.Get("X-SF-Signature"))
		require.Equal(t, "test", r.Header.Get("X-SF-Event"))
		require.NotEmpty(t, r.Header.Get("X-SF-Delivery"))
		if attempts == 1 {
			w.WriteHeader(503)
		} else {
			w.WriteHeader(204)
		}
	}))
	defer server.Close()
	hook, e := svc.Save(f.Context, 0, notification.Input{Name: "local test", URL: server.URL, Events: notification.Events(), Secret: "fake-webhook-secret", Enabled: true})
	require.NoError(t, e)
	raw, e := json.Marshal(hook)
	require.NoError(t, e)
	require.NotContains(t, string(raw), "fake-webhook-secret")
	require.True(t, hook.SecretSet)
	updated, e := svc.Save(f.Context, hook.ID, notification.Input{Name: "renamed receiver", URL: server.URL, Events: notification.Events(), Enabled: true})
	require.NoError(t, e)
	require.Equal(t, hook.ID, updated.ID)
	require.True(t, updated.SecretSet)
	require.NoError(t, svc.Test(f.Context, hook.ID))
	require.NoError(t, svc.RunOnce(context.Background()))
	rows, e := svc.Deliveries(f.Context, hook.ID)
	require.NoError(t, e)
	require.Len(t, rows, 1)
	require.EqualValues(t, 1, rows[0].Attempts)
	require.Equal(t, "pending", rows[0].Status)
	now = now.Add(time.Minute)
	require.NoError(t, svc.RunOnce(context.Background()))
	rows, e = svc.Deliveries(f.Context, hook.ID)
	require.NoError(t, e)
	require.Equal(t, "delivered", rows[0].Status)
	require.EqualValues(t, 2, rows[0].Attempts)
}

func TestWebhookFifthAttemptCrashBecomesFailedWithoutResend(t *testing.T) {
	f := testutil.Setup(t)
	key, err := secret.New(bytes.Repeat([]byte{9}, 32))
	require.NoError(t, err)
	now := time.Now().UTC()
	svc := notification.New(f.DB, f.Auth, key, func() time.Time { return now })
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(503) }))
	defer server.Close()
	hook, err := svc.Save(f.Context, 0, notification.Input{Name: "retry bound", URL: server.URL, Secret: "fake-test-secret", Events: notification.Events(), Enabled: true})
	require.NoError(t, err)
	require.NoError(t, svc.Test(f.Context, hook.ID))
	for i := 0; i < 6; i++ {
		require.NoError(t, svc.RunOnce(context.Background()))
		now = now.Add(time.Minute)
	}
	require.Equal(t, 5, calls)
	rows, err := svc.Deliveries(f.Context, hook.ID)
	require.NoError(t, err)
	require.Equal(t, "failed", rows[0].Status)
	// Simulate a crash after persisting the final dispatch but before its outcome.
	require.NoError(t, f.DB.Model(&model.WebhookDelivery{}).Where("id = ?", rows[0].ID).Updates(map[string]any{"status": "delivering", "next_attempt_at": now.Add(-time.Minute)}).Error)
	require.NoError(t, svc.RunOnce(context.Background()))
	rows, err = svc.Deliveries(f.Context, hook.ID)
	require.NoError(t, err)
	require.Equal(t, "failed", rows[0].Status)
	require.Equal(t, "SF_WEBHOOK_INTERRUPTED", rows[0].LastError)
	require.Equal(t, 5, calls)
}

func TestDisabledWebhookDoesNotStarveEnabledDeliveries(t *testing.T) {
	f := testutil.Setup(t)
	key, err := secret.New(bytes.Repeat([]byte{9}, 32))
	require.NoError(t, err)
	now := time.Now().UTC()
	svc := notification.New(f.DB, f.Auth, key, func() time.Time { return now })
	delivered := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		delivered++
		w.WriteHeader(204)
	}))
	defer server.Close()
	disabled, err := svc.Save(f.Context, 0, notification.Input{Name: "disabled", URL: server.URL, Secret: "fake-secret", Events: notification.Events(), Enabled: false})
	require.NoError(t, err)
	enabled, err := svc.Save(f.Context, 0, notification.Input{Name: "enabled", URL: server.URL, Secret: "fake-secret", Events: notification.Events(), Enabled: true})
	require.NoError(t, err)
	for i := 0; i < 120; i++ {
		require.NoError(t, f.DB.Create(&model.WebhookDelivery{WebhookID: disabled.ID, Event: "change.succeeded", Payload: `{}`, Status: "pending", NextAttemptAt: now, CreatedAt: now, UpdatedAt: now}).Error)
	}
	require.NoError(t, svc.Test(f.Context, enabled.ID))
	require.NoError(t, svc.RunOnce(context.Background()))
	require.Equal(t, 1, delivered)
	rows, err := svc.Deliveries(f.Context, enabled.ID)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, "delivered", rows[0].Status)
	// Disabling a webhook cancels pending deliveries so they never spin or flood on re-enable.
	require.NoError(t, svc.Test(f.Context, enabled.ID))
	_, err = svc.Save(f.Context, enabled.ID, notification.Input{Name: enabled.Name, URL: enabled.URL, Events: enabled.Events, Enabled: false})
	require.NoError(t, err)
	rows, err = svc.Deliveries(f.Context, enabled.ID)
	require.NoError(t, err)
	require.Equal(t, "canceled", rows[0].Status)
}

func TestWebhookEnforcesEgressAllowlist(t *testing.T) {
	f := testutil.Setup(t)
	key, err := secret.New(bytes.Repeat([]byte{9}, 32))
	require.NoError(t, err)
	now := time.Now().UTC()
	svc := notification.New(f.DB, f.Auth, key, func() time.Time { return now })
	policy, err := egress.New(egress.Config{Allowlist: []string{"allowed.example"}})
	require.NoError(t, err)
	svc.SetEgress(policy)
	_, err = svc.Save(f.Context, 0, notification.Input{Name: "blocked", URL: "http://169.254.169.254/latest/meta-data", Secret: "fake-secret", Events: notification.Events(), Enabled: true})
	require.ErrorContains(t, err, "allowlist")
	// Pre-existing webhook stored before policy tightening is also blocked on send.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	defer server.Close()
	openSvc := notification.New(f.DB, f.Auth, key, func() time.Time { return now })
	hook, err := openSvc.Save(f.Context, 0, notification.Input{Name: "legacy", URL: server.URL, Secret: "fake-secret", Events: notification.Events(), Enabled: true})
	require.NoError(t, err)
	require.NoError(t, openSvc.Test(f.Context, hook.ID))
	require.NoError(t, svc.RunOnce(context.Background()))
	rows, err := svc.Deliveries(f.Context, hook.ID)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, "SF_EGRESS_DENIED", rows[0].LastError)
}
