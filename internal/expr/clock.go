package expr

import (
	"context"
	"time"
)

type nowKey struct{}

// WithNow gives a collection snapshot or offline fixture a consistent CEL now.
// It changes expression input only, never context deadlines or cost accounting.
func WithNow(ctx context.Context, at time.Time) context.Context {
	return context.WithValue(ctx, nowKey{}, at)
}

// Now returns the snapshot time, or wall time when no snapshot was provided.
func Now(ctx context.Context) time.Time {
	if at, ok := ctx.Value(nowKey{}).(time.Time); ok {
		return at
	}
	return time.Now()
}
