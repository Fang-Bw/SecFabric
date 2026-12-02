package dispatch

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func quotaSettings(t *testing.T, manual, dispatch, window int) change.Settings {
	t.Helper()
	settings := change.DefaultSettings()
	require.NoError(t, json.Unmarshal([]byte(fmt.Sprintf(`{"rateLimit":%d,"rateWindowSeconds":%d,"dispatchRateLimit":%d,"dispatchRateWindowSeconds":%d}`, manual, window, dispatch, window)), &settings))
	return settings
}

func TestR28aDispatchQuotaIsolationAndWindow(t *testing.T) {
	exerciseDispatchQuota(t, testutil.Setup(t))
}
func TestPostgresR28aDispatchQuotaIsolationAndWindow(t *testing.T) {
	exerciseDispatchQuota(t, testutil.Postgres(t))
}
func exerciseDispatchQuota(t *testing.T, metadata testutil.Metadata) {
	f := newEngineFixture(t, metadata)
	require.NoError(t, f.changes.UpdateSettings(f.Context, quotaSettings(t, 1, 2, 60)))
	manual := change.Request{Capability: "ticket.create", Selector: f.rule.Target, Input: map[string]any{"title": "Manual ticket", "description": "Manual request", "priority": "p3", "type": "incident"}, Reason: "Manual investigation", IdempotencyKey: "manual-1"}
	first, err := f.changes.Create(f.Context, manual)
	require.NoError(t, err)
	require.Equal(t, "succeeded", first.Status)
	for i := 1; i <= 3; i++ {
		req := event(i)
		req.Event["host_ip"] = fmt.Sprintf("192.0.2.%d", 20+i)
		out, err := f.service.Execute(f.Context, req)
		require.NoError(t, err)
		require.Len(t, out.Matches, 1)
		if i <= 2 {
			require.Equal(t, "created", out.Matches[0].Result)
			continue
		}
		require.Equal(t, "failed", out.Matches[0].Result)
		require.Equal(t, "SF_GUARD_RATE", out.Matches[0].FailureCode)
		require.Contains(t, out.Matches[0].FailureMessage, "Dispatch")
	}
	manual.IdempotencyKey = "manual-2"
	_, err = f.changes.Create(f.Context, manual)
	var denied *auth.Error
	require.ErrorAs(t, err, &denied)
	require.Equal(t, "SF_GUARD_RATE", denied.Code)
	f.now = f.now.Add(60 * time.Second)
	out, err := f.service.Execute(f.Context, event(10))
	require.NoError(t, err)
	require.Equal(t, "created", out.Matches[0].Result)
	_, err = f.changes.Create(f.Context, manual)
	require.NoError(t, err)
}

func TestR28aDispatchDoesNotConsumeManualQuota(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	require.NoError(t, f.changes.UpdateSettings(f.Context, quotaSettings(t, 1, 1, 3600)))
	out, err := f.service.Execute(f.Context, event(1))
	require.NoError(t, err)
	require.Equal(t, "created", out.Matches[0].Result)
	_, err = f.changes.Create(f.Context, change.Request{Capability: "ticket.create", Selector: f.rule.Target, Input: map[string]any{"title": "Manual investigation", "description": "Manual request", "priority": "p3", "type": "incident"}, Reason: "Manual investigation", IdempotencyKey: "manual"})
	require.NoError(t, err)
}

func TestR28aSettingsDefaultsValidationAndLegacy(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	legacy := `{"rateLimit":7,"rateWindowSeconds":90,"batchThreshold":5}`
	require.NoError(t, f.DB.Create(&model.Setting{Key: "governance", Value: legacy, UpdatedAt: f.now}).Error)
	settings, err := f.changes.Settings(f.Context)
	require.NoError(t, err)
	var fields map[string]any
	require.NoError(t, json.Unmarshal([]byte(metastore.JSON(settings)), &fields))
	require.Equal(t, float64(300), fields["dispatchRateLimit"])
	require.Equal(t, float64(3600), fields["dispatchRateWindowSeconds"])
	require.Equal(t, 7, settings.RateLimit)
	require.Equal(t, 90, settings.RateWindowSeconds)
	for _, field := range []string{"dispatchRateLimit", "dispatchRateWindowSeconds"} {
		for _, value := range []int{0, -1, 100001} {
			invalid := settings
			require.NoError(t, json.Unmarshal([]byte(fmt.Sprintf(`{"%s":%d}`, field, value)), &invalid))
			require.Error(t, f.changes.UpdateSettings(f.Context, invalid), "%s=%d", field, value)
		}
	}
	require.NoError(t, f.changes.UpdateSettings(f.Context, quotaSettings(t, 9, 10000, 86400)))
	saved, err := f.changes.Settings(f.Context)
	require.NoError(t, err)
	require.Contains(t, metastore.JSON(saved), `"dispatchRateLimit":10000`)
	require.Contains(t, metastore.JSON(saved), `"dispatchRateWindowSeconds":86400`)
}

func TestR28aLinkageCreateAndCommentsUseDispatchQuota(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	settings := quotaSettings(t, 1, 1, 3600)
	settings.AllowSelfApproval = true
	require.NoError(t, f.c.UpdateSettings(f.Context, settings))
	// Exhaust the caller's manual ticket.create and ticket.comment quotas first.
	ticket, err := f.c.Create(f.Context, change.Request{Capability: "ticket.create", Selector: query.Selector{DeviceIDs: []int64{f.ticket}}, Input: map[string]any{"title": "Manual change", "description": "Manual request", "priority": "p3", "type": "change"}, Reason: "Manual change request", IdempotencyKey: "manual-create"})
	require.NoError(t, err)
	id := ticket.Targets[0].Output.(map[string]any)["ticket_id"]
	_, err = f.c.Create(f.Context, change.Request{Capability: "ticket.comment", Selector: query.Selector{DeviceIDs: []int64{f.ticket}}, Input: map[string]any{"ticket_id": id, "body": "Manual comment"}, Reason: "Manual change comment", IdempotencyKey: "manual-comment"})
	require.NoError(t, err)
	source, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	rows := f.records(t, source.ID)
	require.Len(t, rows, 1)
	require.Equal(t, "created", rows[0].Result)
	_, err = f.c.Decide(f.Context, source.ID, "approve", "Approved planned scope")
	require.NoError(t, err)
	rows = f.records(t, source.ID)
	require.Len(t, rows, 3)
	require.Equal(t, "commented", rows[1].Result)
	require.Equal(t, "failed", rows[2].Result)
	require.Equal(t, "SF_GUARD_RATE", rows[2].FailureCode)
}
