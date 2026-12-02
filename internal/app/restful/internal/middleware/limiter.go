package middleware

import (
	"math"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type entry struct {
	limiter *rate.Limiter
	seen    time.Time
}
type limiter struct {
	mu              sync.Mutex
	entries         map[string]entry
	capacity, burst int
	period          time.Duration
	now             func() time.Time
}

func newLimiter(capacity, burst int, period time.Duration, now func() time.Time) *limiter {
	return &limiter{entries: make(map[string]entry), capacity: capacity, burst: burst, period: period, now: now}
}
func (l *limiter) allow(key string) bool { return l.take(key) == 0 }

// take consumes a token or reports how long admission would currently take.
// Rejected requests never reserve tokens from future callers.
func (l *limiter) take(key string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	e, ok := l.entries[key]
	if !ok {
		l.expire(now)
		if len(l.entries) >= l.capacity {
			return l.nextExpiry(now)
		}
		e.limiter = rate.NewLimiter(rate.Every(l.period/time.Duration(l.burst)), l.burst)
		e.seen = now
	}
	if e.limiter.AllowN(now, 1) {
		// Only advance seen on admitted traffic so blocked callers cannot pin
		// map slots indefinitely.
		e.seen = now
		l.entries[key] = e
		return 0
	}
	l.entries[key] = e
	return time.Duration(math.Ceil((1 - e.limiter.TokensAt(now)) / float64(e.limiter.Limit()) * float64(time.Second)))
}
func (l *limiter) expire(now time.Time) {
	// Because seen only advances when a token is admitted, any entry idle for a
	// full period has refilled to burst and can be evicted without weakening limits.
	for key, e := range l.entries {
		if now.Sub(e.seen) >= l.period {
			delete(l.entries, key)
		}
	}
}

func (l *limiter) nextExpiry(now time.Time) time.Duration {
	wait := l.period
	for _, e := range l.entries {
		if entryWait := e.seen.Add(l.period).Sub(now); entryWait > 0 {
			wait = min(wait, entryWait)
		}
	}
	if wait <= 0 {
		return time.Second
	}
	return wait
}
