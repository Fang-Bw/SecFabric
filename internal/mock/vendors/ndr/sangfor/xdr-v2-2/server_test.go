package xdr22

import (
	"context"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestAllRequestsAgainstIndependentUnsignedByteSigner(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ndr/sangfor-xdr-v2-2")
	require.Empty(t, report.Errors)
	for _, c := range p.Cases {
		if c.Operation == "" {
			continue // Dataset golden rows are exercised by TestC3SangforPackages.
		}
		t.Run(c.Name, func(t *testing.T) {
			key, ok := c.Secret["secret_key"].(string)
			require.True(t, ok)
			server := httptest.NewServer(New(42, key))
			defer server.Close()
			ex := executor.New(executor.Options{})
			defer ex.Close()
			config := map[string]any{"base_url": server.URL, "access_key": "fake-access"}
			device := executor.Device{ID: c.Name, PackageRef: p, Config: config, Secret: c.Secret}
			input := c.Input
			if slices.Contains(c.Tags, "generated") && c.Operation == "alert.list" {
				// The raw request accepts wire JSON rather than the authored
				// operation's paging/time defaults; exercise the same strict mock.
				input = map[string]any{"body": map[string]any{"pageNum": 1, "pageSize": 20, "startTimestamp": 0, "endTimestamp": time.Now().Unix()}}
			}
			_, err := ex.Invoke(context.Background(), device, c.Operation, input)
			require.NoError(t, err)
		})
	}
}

func TestAlertDatasetUsesLastTimestampAndMagnitudeUnits(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ndr/sangfor-xdr-v2-2")
	require.Empty(t, report.Errors)
	require.GreaterOrEqual(t, len(p.Datasets), 1, "The historical alerts dataset must remain available")
	dataset, ok := p.Dataset("alerts")
	require.True(t, ok)
	for _, sample := range []struct {
		value int64
		want  time.Time
	}{
		{1791417540, time.Unix(1791417540, 0)},
		{1791417540123, time.UnixMilli(1791417540123)},
		{99999999999, time.Unix(99999999999, 0)},
		{100000000000, time.UnixMilli(100000000000)},
	} {
		row, err := dataset.Normalize(context.Background(), map[string]any{"lastTimestamp": sample.value})
		require.NoError(t, err)
		require.Equal(t, sample.want.UTC().Format(time.RFC3339Nano), row["event_time"])
		require.Nil(t, row["x-sangfor.first_seen"])
	}
	for _, raw := range []map[string]any{{}, {"lastTimestamp": nil}, {"lastTimestamp": "invalid"}, {"firstTimestamp": 1791417540}} {
		_, err := dataset.Normalize(context.Background(), raw)
		require.Error(t, err, "Missing/invalid lastTimestamp cannot use firstTimestamp or collection time")
	}
}

func TestAlertMockReturnsTwoPagesWithBothTimeUnits(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ndr/sangfor-xdr-v2-2")
	require.Empty(t, report.Errors)
	server := httptest.NewServer(New(42, "fake-xdr-key"))
	defer server.Close()
	ex := executor.New(executor.Options{})
	defer ex.Close()
	started := time.Now().Add(-time.Minute).Truncate(time.Second)
	result, err := ex.Invoke(context.Background(), executor.Device{
		ID: "alerts", PackageRef: p, Config: map[string]any{"base_url": server.URL, "access_key": "fake-access"},
		Secret: map[string]any{"secret_key": "fake-xdr-key"},
	}, "alert.list", nil)
	require.NoError(t, err)
	finished := time.Now().Add(-time.Minute).Truncate(time.Second).Add(123 * time.Millisecond)
	require.Len(t, result.Items, 21)
	require.Equal(t, 2, result.Pages)
	dataset, ok := p.Dataset("alerts")
	require.True(t, ok)
	ids := map[any]bool{}
	for _, raw := range result.Items {
		row, err := dataset.Normalize(context.Background(), raw)
		require.NoError(t, err)
		require.Equal(t, "192.0.2.43", row["host_ip"])
		require.False(t, ids[row["x-sangfor.alert_id"]], "Pagination must not repeat records")
		ids[row["x-sangfor.alert_id"]] = true
		stamp, err := time.Parse(time.RFC3339Nano, row["event_time"].(string))
		require.NoError(t, err)
		require.False(t, stamp.Before(started))
		require.False(t, stamp.After(finished))
	}
}
func TestWrongSigningKeyIsRejected(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ndr/sangfor-xdr-v2-2")
	require.Empty(t, report.Errors)
	server := httptest.NewServer(New(42, "fake-xdr-key"))
	defer server.Close()
	ex := executor.New(executor.Options{})
	defer ex.Close()
	_, err := ex.Invoke(context.Background(), executor.Device{ID: "wrong-key", PackageRef: p, Config: map[string]any{"base_url": server.URL, "access_key": "fake-access"}, Secret: map[string]any{"secret_key": "fake-wrong-key"}}, "allow_list.list", nil)
	require.ErrorContains(t, err, "SF_UPSTREAM_FORBIDDEN")
	require.NotContains(t, err.Error(), "fake-wrong-key")
}
