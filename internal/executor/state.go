package executor

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"golang.org/x/sync/singleflight"
	"golang.org/x/time/rate"
)

type session struct {
	values     map[string]any
	redactions []any
	expires    time.Time
}
type deviceState struct {
	fingerprint        [32]byte
	base               *url.URL
	client             *http.Client
	uncompressedClient *http.Client
	limiter            *rate.Limiter
	sem                chan struct{}
	maxBytes           int64
	insecure           bool
	mu                 sync.Mutex
	session            *session
	login              singleflight.Group
}

func (e *Executor) state(d Device, vars map[string]any, ctx context.Context) (*deviceState, error) {
	h := d.PackageRef.Connector.HTTP
	u, err := e.baseURL(ctx, d, vars)
	if err != nil {
		return nil, err
	}
	base := u.String()
	verify := true
	if h.TLSVerify != nil {
		value, err := e.value(ctx, expr.Authentication, h.TLSVerify, vars, false)
		if err != nil {
			return nil, err
		}
		var ok bool
		verify, ok = value.(bool)
		if !ok {
			return nil, failure("SF_EXPR_EVAL", "tlsVerify must return boolean", nil)
		}
	}
	raw, err := json.Marshal([]any{d.Config, d.Secret, d.PackageRef.Connector, d.RateLimit, d.MaxConcurrency, base, verify})
	if err != nil {
		return nil, failure("SF_UPSTREAM_PROTOCOL", "device settings must be JSON values", nil)
	}
	fingerprint := sha256.Sum256(raw)
	e.mu.Lock()
	defer e.mu.Unlock()
	if state := e.devices[d.ID]; state != nil && state.fingerprint == fingerprint {
		return state, nil
	}
	timeout := 30 * time.Second
	if h.Timeout != "" {
		timeout, err = time.ParseDuration(h.Timeout)
		if err != nil || timeout <= 0 {
			return nil, failure("SF_UPSTREAM_PROTOCOL", "invalid HTTP timeout", nil)
		}
	}
	limit := h.RateLimit
	if d.RateLimit != nil {
		limit = *d.RateLimit
	}
	if limit.RPS == 0 {
		limit = pkgspec.RateLimit{RPS: 5, Burst: 10}
	}
	if limit.RPS <= 0 || limit.Burst <= 0 {
		return nil, failure("SF_UPSTREAM_PROTOCOL", "invalid rate limit", nil)
	}
	concurrent := h.MaxConcurrency
	if d.MaxConcurrency > 0 {
		concurrent = d.MaxConcurrency
	}
	if concurrent == 0 {
		concurrent = 4
	}
	if concurrent < 1 {
		return nil, failure("SF_UPSTREAM_PROTOCOL", "invalid concurrency limit", nil)
	}
	maxBytes, err := pkgspec.ResponseLimit(h.MaxResponseBytes)
	if err != nil {
		return nil, failure("SF_UPSTREAM_PROTOCOL", err.Error(), nil)
	}
	transport := e.options.Egress.Transport(verify)
	client := &http.Client{Transport: transport, Timeout: timeout, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if !sameOrigin(u, req.URL) {
			return failure("SF_EGRESS_DENIED", "redirect leaves device origin", nil)
		}
		if len(via) >= 10 {
			return fmt.Errorf("too many redirects")
		}
		return nil
	}}
	// Keep separate immutable transports: opting one request out of the
	// automatic Accept-Encoding header must not affect concurrent legacy calls.
	uncompressedTransport := transport.Clone()
	uncompressedTransport.DisableCompression = true
	uncompressedClient := *client
	uncompressedClient.Transport = uncompressedTransport
	state := &deviceState{fingerprint: fingerprint, base: u, client: client, uncompressedClient: &uncompressedClient, limiter: rate.NewLimiter(rate.Limit(limit.RPS), limit.Burst), sem: make(chan struct{}, concurrent), maxBytes: maxBytes, insecure: !verify}
	if old := e.devices[d.ID]; old != nil {
		old.closeIdleConnections()
	}
	e.devices[d.ID] = state
	return state, nil
}

func (s *deviceState) closeIdleConnections() {
	s.client.CloseIdleConnections()
	if s.uncompressedClient != nil {
		s.uncompressedClient.CloseIdleConnections()
	}
}
func sameOrigin(a, b *url.URL) bool { return a.Scheme == b.Scheme && a.Host == b.Host }
func (s *deviceState) acquire(ctx context.Context) error {
	if err := s.limiter.Wait(ctx); err != nil {
		if ctx.Err() != nil {
			return failure("SF_UPSTREAM_TIMEOUT", "device call context expired", nil)
		}
		return failure("SF_RATE_LIMITED", "device rate limit wait exceeded deadline", nil)
	}
	select {
	case s.sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return failure("SF_RATE_LIMITED", "device concurrency wait exceeded deadline", nil)
	}
}
