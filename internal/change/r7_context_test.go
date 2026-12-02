package change_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestR7GuardRejectionIncludesMatchedProtectionAndPrefixThreshold(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	_, err := f.s.SaveProtected(f.Context, 0, change.ProtectedInput{Kind: "ip", Value: "192.0.2.8", Reason: "Core DNS resolver"})
	require.NoError(t, err)
	_, err = f.s.Create(f.Context, f.request("192.0.2.8"))
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_GUARD_PROTECTED", safe.Code)
	require.Equal(t, "192.0.2.8", safe.Details["value"])
	require.Equal(t, "Core DNS resolver", safe.Details["reason"])
	_, err = f.s.Create(f.Context, f.request("64.0.0.0/8"))
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_GUARD_TARGET_BROAD", safe.Code)
	require.Equal(t, 16, safe.Details["rejectPrefix"])
	require.Equal(t, 8, safe.Details["prefix"])
	require.Equal(t, "IPv4", safe.Details["family"])
}

func TestR7RollbackContextSurvivesDetailReload(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	created, err := f.s.Create(f.Context, f.request("192.0.2.8"))
	require.NoError(t, err)
	rollbackStarted := time.Now()
	_, err = f.s.Rollback(f.Context, created.ID, "Incident resolved", false)
	require.NoError(t, err)
	rollbackFinished := time.Now()
	restarted := change.New(f.DB, f.Auth, f.devices, f.exec, change.Options{})
	got, err := restarted.Get(f.Context, created.ID)
	require.NoError(t, err)
	raw, err := json.Marshal(got)
	require.NoError(t, err)
	var view map[string]any
	require.NoError(t, json.Unmarshal(raw, &view))
	records, ok := view["rollbacks"].([]any)
	require.True(t, ok, "detail must include rollback audit context")
	require.Len(t, records, 1)
	record := records[0].(map[string]any)
	require.Equal(t, "admin", record["actorName"])
	require.Equal(t, "Incident resolved", record["reason"])
	require.Equal(t, false, record["retry"])
	when, err := time.Parse(time.RFC3339Nano, record["at"].(string))
	require.NoError(t, err)
	require.False(t, when.Before(rollbackStarted))
	require.False(t, when.After(rollbackFinished))
}

func TestR7TTLExpiryUsesTheCreationInstant(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	now := f.now
	f.s = change.New(f.DB, f.Auth, f.devices, f.exec, change.Options{Now: func() time.Time { now = now.Add(time.Microsecond); return now }})
	created, err := f.s.Create(f.Context, f.request("192.0.2.82"))
	require.NoError(t, err)
	require.Equal(t, time.Hour, created.ExpireAt.Sub(created.CreatedAt))
	require.Equal(t, "1h0m0s", created.TTL)
}
