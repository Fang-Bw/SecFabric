package dataquery

import (
	"context"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/stretchr/testify/require"
)

func TestSessionIsolationTTLAndLRU(t *testing.T) {
	now := time.Now()
	c := newCache(Options{SessionTTL: time.Minute, MaxSessionsPerUser: 2, MaxSessionRows: 3, MaxSessionBytes: 100000, Now: func() time.Time { return now }})
	makeSession := func(user int64) *session { return &session{Owner: user, Rows: []map[string]any{{"pname": "sh"}}} }
	a, err := c.put(makeSession(1))
	require.NoError(t, err)
	b, err := c.put(makeSession(1))
	require.NoError(t, err)
	require.NotEqual(t, a, b)
	_, err = c.get(2, a)
	require.Error(t, err)
	_, err = c.get(1, a)
	require.NoError(t, err)
	_, err = c.put(makeSession(1))
	require.NoError(t, err)
	_, err = c.get(1, b)
	require.Error(t, err)
	now = now.Add(time.Minute)
	_, err = c.get(1, a)
	require.Error(t, err)
	_, err = c.put(&session{Owner: 1, Rows: make([]map[string]any, 4)})
	require.Error(t, err)
}
func TestStatisticsAndExport(t *testing.T) {
	k, _ := datakind.Lookup("intel")
	from := time.Date(2026, 10, 6, 0, 0, 0, 0, time.UTC)
	s := session{Kind: k, Time: filter.TimeRange{From: from, To: from.Add(3 * time.Hour)}, Rows: []map[string]any{{"event_time": from.Format(time.RFC3339), "tags": []any{"a", "a", "b"}, "ioc_value": "=danger"}, {"event_time": from.Add(2 * time.Hour).Format(time.RFC3339), "tags": []any{"a"}, "ioc_value": "safe"}}, Basis: Basis{Fetched: 10, Matched: 2, Truncated: true}}
	tl, err := timeline(&s, "1h")
	require.NoError(t, err)
	require.Len(t, tl.Buckets, 3)
	require.Equal(t, 0, tl.Buckets[1].Count)
	require.Equal(t, s.Basis, tl.Basis)
	top, err := topValues(&s, "tags", 10)
	require.NoError(t, err)
	require.Equal(t, 2, top.Items[0].Count)
	require.Equal(t, 100., top.Items[0].Percent)
	require.Equal(t, 1, top.Items[1].Count)
	_, err = groupValues(&s, []string{"host_ip", "host_name", "severity", "ioc_value"}, 50)
	require.Error(t, err)
	out, err := exportRows(&s, "csv", []string{"ioc_value"}, 1)
	require.NoError(t, err)
	require.Contains(t, string(out.Body), "'=danger")
	require.Equal(t, 1, out.Rows)
	require.True(t, out.Truncated)
	require.Contains(t, out.Filename, "intel")
	_, err = exportRows(&s, "json", []string{"unknown"}, 10)
	require.Error(t, err)
	rows := []map[string]any{{"severity": 10.}, {"severity": 2.}, {"severity": nil}}
	require.NoError(t, sortRows(rows, []Sort{{Field: "severity"}}, k.FieldMap()))
	require.Equal(t, 2., rows[0]["severity"])
}
func TestBudgetWaitsForUnusedReservation(t *testing.T) {
	b := &rowBudget{left: 10}
	require.Equal(t, 10, b.take(context.Background(), 10))
	done := make(chan int, 1)
	go func() { done <- b.take(context.Background(), 10) }()
	select {
	case <-done:
		t.Fatal("must wait for pending source to release unused rows")
	case <-time.After(10 * time.Millisecond):
	}
	b.release(7)
	select {
	case n := <-done:
		require.Equal(t, 7, n)
	case <-time.After(time.Second):
		t.Fatal("budget waiter stuck")
	}
	b.release(0)
}
