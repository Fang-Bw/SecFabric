package middleware

import (
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestLimiterBoundedKeysAndRefill(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := newLimiter(2, 2, time.Minute, func() time.Time { return now })
	require.True(t, l.allow("one"))
	require.True(t, l.allow("one"))
	require.False(t, l.allow("one"))
	require.True(t, l.allow("two"))
	require.False(t, l.allow("three"))
	require.Len(t, l.entries, 2)
	now = now.Add(time.Minute)
	require.True(t, l.allow("one"))
	now = now.Add(31 * time.Minute)
	require.True(t, l.allow("three"))
	require.LessOrEqual(t, len(l.entries), 2)
}

func TestLimiterRejectedRequestsDoNotPinCapacity(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := newLimiter(2, 1, time.Minute, func() time.Time { return now })
	require.True(t, l.allow("attacker-1"))
	require.True(t, l.allow("attacker-2"))
	// Repeated rejected attempts inside the window must not keep extending seen.
	now = now.Add(30 * time.Second)
	require.False(t, l.allow("attacker-1"))
	require.False(t, l.allow("attacker-2"))
	require.False(t, l.allow("legit"))
	// Once one full refill period passes since the last admitted call, idle
	// fully-refilled buckets expire so new legitimate keys are admitted.
	now = now.Add(30 * time.Second)
	require.True(t, l.allow("legit"))
}
