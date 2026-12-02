package dispatch

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func jsonView(t *testing.T, value any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(value)
	require.NoError(t, err)
	var out map[string]any
	require.NoError(t, json.Unmarshal(raw, &out))
	return out
}

func TestR26EnrichmentIPBeforeHostname(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	req := event(1)
	req.Event["host_name"] = "different-name"
	out, err := f.service.Execute(f.Context, req)
	require.NoError(t, err)
	require.Empty(t, out.Matches[0].EnrichmentError)
	require.Contains(t, out.Matches[0].Ticket["description"], "Synthetic Owner")
	records, err := f.service.ListRecords(f.Context, 1, 20)
	require.NoError(t, err)
	require.Equal(t, "ip", jsonView(t, records.Items[0])["enrichmentMethod"])
}

func TestR26EnrichmentWithoutCMDBIsNotAttempted(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	r := f.rule
	r.CMDB = query.Selector{}
	_, err := f.service.SaveRule(f.Context, r.ID, r)
	require.NoError(t, err)
	out, err := f.service.Preview(f.Context, event(1))
	require.NoError(t, err)
	require.Empty(t, out.Matches[0].EnrichmentError)
	require.NotContains(t, out.Matches[0].Ticket["description"], "Synthetic Owner")
}

func TestR26FailedRecordsDoNotCountOrAnchorFloodWindow(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	for i := 0; i < f.rule.WindowLimit; i++ {
		at := f.now.Add(-30 * time.Minute)
		require.NoError(t, f.DB.Create(&model.DispatchRecord{RuleID: f.rule.ID, DeviceID: f.rule.Target.DeviceIDs[0], DedupKey: "192.0.2.10", RequestKey: string(rune('a' + i)), Result: "failed", WindowStartedAt: at, CreatedAt: at, UpdatedAt: at}).Error)
	}
	out, err := f.service.Execute(f.Context, event(1))
	require.NoError(t, err)
	require.Equal(t, "created", out.Matches[0].Result)
	var row model.DispatchRecord
	require.NoError(t, f.DB.Order("id DESC").First(&row).Error)
	require.WithinDuration(t, f.now, row.WindowStartedAt, time.Millisecond)
}

func TestR26ReasonUsesCharactersAndRejectsBeforeReservation(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	for _, reason := range []string{"中危", "  中危  ", "abc"} {
		req := event(1)
		req.Reason = reason
		_, err := f.service.Execute(f.Context, req)
		var safe *auth.Error
		require.ErrorAs(t, err, &safe)
		require.Equal(t, 400, safe.Status)
		require.Equal(t, "SF_GUARD_REASON", safe.Code)
	}
	var count int64
	require.NoError(t, f.DB.Model(&model.DispatchRecord{}).Count(&count).Error)
	require.Zero(t, count)
	req := event(1)
	req.Reason = "中危告警"
	out, err := f.service.Execute(f.Context, req)
	require.NoError(t, err)
	require.Equal(t, "created", out.Matches[0].Result)
}

func TestR26FailureCodeAndSafeMessageReturned(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	f.ticketFailed.Store(true)
	out, err := f.service.Execute(f.Context, event(1))
	require.NoError(t, err)
	require.Equal(t, "failed", out.Matches[0].Result)
	response := jsonView(t, out.Matches[0])
	require.Equal(t, "SF_UPSTREAM_HTTP", response["failureCode"])
	require.NotEmpty(t, response["failureMessage"])
	records, err := f.service.ListRecords(f.Context, 1, 20)
	require.NoError(t, err)
	require.Equal(t, response["failureCode"], records.Items[0].FailureCode)
	require.NotContains(t, jsonView(t, records.Items[0])["failureMessage"], "fake-private")
}

func TestR26RuleRejectsUnsupportedTicketType(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	r := f.rule
	r.TicketType = "change"
	_, err := f.service.SaveRule(f.Context, r.ID, r)
	require.Error(t, err)
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_CAPABILITY_UNSUPPORTED", safe.Code)
}

func TestR26RuleWithoutOrderAppends(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	r := f.rule
	r.ID = 0
	r.Name = "Appended"
	r.Order = 0
	saved, err := f.service.SaveRule(f.Context, 0, r)
	require.NoError(t, err)
	require.Equal(t, f.rule.Order+1, saved.Order)
}

func TestR26RuleAndRecordReadMetadata(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	out, err := f.service.Execute(f.Context, event(1))
	require.NoError(t, err)
	old := f.now.Add(-25 * time.Hour)
	require.NoError(t, f.DB.Create(&model.DispatchRecord{RuleID: f.rule.ID, DeviceID: f.rule.Target.DeviceIDs[0], RequestKey: "fake-old", DedupKey: "old", Result: "failed", WindowStartedAt: old, CreatedAt: old, UpdatedAt: old}).Error)
	rules, err := f.service.ListRules(f.Context, 1, 20)
	require.NoError(t, err)
	view := jsonView(t, rules.Items[0])
	require.EqualValues(t, 1, view["hits24h"])
	require.EqualValues(t, 0, view["failures24h"])
	require.NotEmpty(t, view["targetDevices"])
	records, err := f.service.ListRecords(f.Context, 1, 20)
	require.NoError(t, err)
	for _, record := range records.Items {
		if record.ChangeID != out.Matches[0].ChangeID {
			continue
		}
		view = jsonView(t, record)
		require.Equal(t, f.rule.Name, view["ruleName"])
		require.Equal(t, "Dispatch ITSM", view["deviceName"])
		require.NotEmpty(t, view["deviceVendor"])
	}
}

func TestR26LegacyFailureHasSafeFallback(t *testing.T) {
	for _, code := range []string{"", "upstream-private-password"} {
		row := model.DispatchRecord{Result: "failed", FailureCode: code}
		record := recordDTO(row)
		require.Equal(t, "SF_INTERNAL", record.FailureCode)
		require.NotEmpty(t, record.FailureMessage)
		require.NotContains(t, record.FailureMessage, "password")
		match := recordMatch(Match{}, row)
		require.Equal(t, record.FailureCode, match.FailureCode)
	}
}
func TestR26SavedRuleReturnsTargetMetadata(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	require.Len(t, f.rule.TargetDevices, 1)
	require.Equal(t, "Dispatch ITSM", f.rule.TargetDevices[0].Name)
	out, err := f.service.Preview(f.Context, event(1))
	require.NoError(t, err)
	require.Equal(t, f.rule.TargetDevices[0].Vendor, out.Matches[0].DeviceVendor)
}
