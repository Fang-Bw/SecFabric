package dataquery

import (
	"context"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestDatasetDeadlineIsTimeoutNotMappingFailure(t *testing.T) {
	p, report := pkgspec.Load("../../packages/demo/demo-hids")
	require.Empty(t, report.Errors)
	d, ok := p.Dataset("event-process_start")
	require.True(t, ok)
	e := executor.New(executor.Options{})
	defer e.Close()
	s := &Service{executor: e}
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	matcher, err := filter.Compile(filter.Node{}, nil)
	require.NoError(t, err)
	tr := filter.TimeRange{From: time.Now().Add(-time.Hour), To: time.Now()}
	for _, limit := range []int{0, 100} {
		source, rows := s.fetchDataset(ctx, model.Device{ID: 1}, executor.Device{ID: "expired", PackageRef: p}, d, Request{}, tr, matcher, limit)
		require.Equal(t, "timeout", source.Status)
		require.Equal(t, "SF_UPSTREAM_TIMEOUT", source.ErrorCode)
		require.Zero(t, source.MappingErrors)
		require.Empty(t, rows)
	}
}

// A deadline can pass before its timer goroutine closes Done. Model that
// scheduling window without relying on machine load or millisecond sleeps.
type unsignaledDeadline struct {
	context.Context
	at time.Time
}

func (c unsignaledDeadline) Deadline() (time.Time, bool) { return c.at, true }

func TestDatasetExpiredDeadlineDoesNotWaitForTimerSignal(t *testing.T) {
	p, report := pkgspec.Load("../../packages/demo/demo-hids")
	require.Empty(t, report.Errors)
	d, ok := p.Dataset("event-process_start")
	require.True(t, ok)
	ctx := unsignaledDeadline{Context: context.Background(), at: time.Now().Add(-time.Second)}
	require.NoError(t, ctx.Err())
	s := &Service{}
	source, rows := s.fetchDataset(ctx, model.Device{ID: 1}, executor.Device{PackageRef: p}, d, Request{}, filter.TimeRange{}, nil, 0)
	require.Equal(t, "timeout", source.Status)
	require.Equal(t, "SF_UPSTREAM_TIMEOUT", source.ErrorCode)
	require.Empty(t, rows)
}
