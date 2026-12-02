package mockvendor

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func loadPackage(t *testing.T) *pkgspec.Package {
	t.Helper()
	p, report := pkgspec.Load("../../../../../../packages/identity/tencent-bh")
	require.Empty(t, report.Errors, report.String())
	return p
}

func strictDevice(t *testing.T, p *pkgspec.Package) (*executor.Executor, executor.Device) {
	t.Helper()
	server := httptest.NewServer(New(41, "fake-b4-credential"))
	t.Cleanup(server.Close)
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	return e, executor.Device{ID: "bh-docs-contract", PackageRef: p,
		Config: map[string]any{"base_url": server.URL, "region": "ap-guangzhou"},
		Secret: map[string]any{"credential": "fake-b4-credential", "secret_id": "fake-b4-secret-id"}}
}

func TestR19TencentBHOfflineContracts(t *testing.T) {
	result := pkgtest.Run(context.Background(), loadPackage(t), "")
	require.NotEmpty(t, result.Cases)
	for _, c := range result.Cases {
		t.Run(c.Name, func(t *testing.T) { require.Equal(t, "PASS", c.Status, c.Message) })
	}
}

func TestR19TencentBHSessionDatasetTimeRange(t *testing.T) {
	p := loadPackage(t)
	dataset, ok := p.Dataset("event-login")
	require.True(t, ok)
	tr := filter.TimeRange{From: time.Date(2026, 10, 8, 0, 0, 0, 0, time.UTC), To: time.Date(2026, 10, 9, 0, 0, 0, 0, time.UTC)}
	plan, err := dataset.Plan(context.Background(), filter.Node{}, tr, false)
	require.NoError(t, err)
	e, device := strictDevice(t, p)
	result, err := e.Invoke(context.Background(), device, "listsessions", plan.Input)
	require.NoError(t, err, "dataset must send StartTime and Kind accepted by SC-S16")
	require.Len(t, result.Items, 1)
	require.True(t, plan.TimePushed)
	require.Equal(t, "2026-10-08T00:00:00Z", plan.Input["start_time"])
	require.Equal(t, "2026-10-09T00:00:00Z", plan.Input["end_time"])
	row, err := dataset.Normalize(context.Background(), result.Items[0])
	require.NoError(t, err)
	require.Equal(t, "fixture-user", row["login_user"])
}

func TestR19TencentBHSessionSearchModes(t *testing.T) {
	p := loadPackage(t)
	e, device := strictDevice(t, p)
	for _, input := range []map[string]any{
		{"id": "session-41"},
		{"start_time": "2026-10-08T00:00:00Z", "kind": 1},
		{"start_time": "2026-10-08T00:00:00Z", "kind": 2},
		{"start_time": "2026-10-08T00:00:00Z", "kind": 3},
		{"start_time": "2026-10-08T00:00:00Z", "kind": 4},
	} {
		result, err := e.Invoke(context.Background(), device, "listsessions", input)
		require.NoError(t, err, "%v", input)
		require.Len(t, result.Items, 1)
	}
	for _, input := range []map[string]any{
		{}, {"id": ""}, {"start_time": "2026-10-08T00:00:00Z"}, {"kind": 1},
		{"start_time": "2026-10-08T00:00:00Z", "kind": 5},
		{"start_time": "2026-10-08T00:00:00Z", "kind": 1, "filters": []any{}},
	} {
		_, err := e.Invoke(context.Background(), device, "listsessions", input)
		require.ErrorContains(t, err, "SF_INPUT_INVALID", "%v", input)
	}
}

func TestR19TencentBHAccountDocumentedID(t *testing.T) {
	p := loadPackage(t)
	e, device := strictDevice(t, p)
	result, err := e.Invoke(context.Background(), device, "listusers", nil)
	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	dataset, ok := p.Dataset("asset-account")
	require.True(t, ok)
	row, err := dataset.Normalize(context.Background(), result.Items[0])
	require.NoError(t, err, "SC-S17 User.Id must supply account_id")
	require.Equal(t, "123", row["account_id"])
	for _, raw := range []map[string]any{{"UserName": "fixture-user"}, {"UserName": "fixture-user", "Id": nil}, {"UserName": "fixture-user", "UserId": 99}} {
		row, err := dataset.Normalize(context.Background(), raw)
		require.NoError(t, err, "missing Id keeps the account row without inventing an identifier")
		require.Nil(t, row["account_id"])
		require.Equal(t, "fixture-user", row["account_name"])
	}
}

func TestR19TencentBHProbeAgainstStrictMock(t *testing.T) {
	p := loadPackage(t)
	e, device := strictDevice(t, p)
	result, err := e.Invoke(context.Background(), device, p.Probe.Operation, p.Probe.Input)
	require.NoError(t, err, "connectivity probe must satisfy its operation input contract")
	require.Equal(t, 200, result.Status)
}
