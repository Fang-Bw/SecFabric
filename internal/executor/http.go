package executor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type response struct {
	status    int
	headers   http.Header
	body      any
	truncated bool
}

func (r *response) vars() map[string]any {
	headers := map[string]any{}
	for k, v := range r.headers {
		headers[k] = strings.Join(v, ", ")
		headers[strings.ToLower(k)] = strings.Join(v, ", ")
	}
	return map[string]any{"status": r.status, "headers": headers, "body": r.body}
}
func (e *Executor) send(ctx context.Context, s *deviceState, w *wireRequest, idempotent bool) (*response, error) {
	for attempt := 0; attempt < 3; attempt++ {
		result, retry, err := e.attempt(ctx, s, w)
		if !idempotent || !retry || attempt == 2 {
			return result, err
		}
		delay := e.options.RetryDelay * time.Duration(1<<attempt)
		if result != nil {
			delay = retryAfterDelay(result.headers.Get("Retry-After"), e.expr.Now(), delay)
		}
		if err := waitRetry(ctx, delay, s.client.Timeout); err != nil {
			return nil, err
		}
	}
	panic("unreachable retry loop")
}

// Each retry wait is bounded even when a direct caller has no deadline. Keep
// the existing per-attempt HTTP timeout and never retry before Retry-After.
func waitRetry(ctx context.Context, delay, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return failure("SF_UPSTREAM_TIMEOUT", "upstream retry deadline exceeded", nil)
	case <-timer.C:
		return nil
	}
}
func (e *Executor) attempt(ctx context.Context, s *deviceState, w *wireRequest) (*response, bool, error) {
	if !sameOrigin(s.base, w.url) {
		return nil, false, failure("SF_EGRESS_DENIED", "request leaves device origin", nil)
	}
	if err := s.acquire(ctx); err != nil {
		return nil, false, err
	}
	defer func() { <-s.sem }()
	request, err := http.NewRequestWithContext(ctx, w.method, w.url.String(), bytes.NewReader(w.body))
	if err != nil {
		return nil, false, failure("SF_UPSTREAM_PROTOCOL", "invalid HTTP request", nil)
	}
	request.Header = w.headers.Clone()
	client := *s.client
	if w.disableCompression {
		client = *s.uncompressedClient
	}
	checkRedirect := client.CheckRedirect
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		// The original mutation can succeed before redirecting to a missing
		// resource. The final response alone cannot establish non-application.
		w.mayHaveWritten = true
		return checkRedirect(req, via)
	}
	received, err := client.Do(request)
	if err != nil {
		w.mayHaveWritten = w.mayHaveWritten || requestMayHaveWritten(err)
		return transportError(err)
	}
	// Explicit client rejection proves this attempt did not apply. A server
	// timeout, server error or malformed success can still conceal a write.
	w.mayHaveWritten = w.mayHaveWritten || received.StatusCode < 400 || received.StatusCode >= 500 || received.StatusCode == http.StatusRequestTimeout
	defer received.Body.Close()
	body, err := io.ReadAll(io.LimitReader(received.Body, s.maxBytes+1))
	if err != nil {
		return transportError(err)
	}
	result := &response{status: received.StatusCode, headers: received.Header.Clone(), truncated: int64(len(body)) > s.maxBytes}
	if result.truncated {
		body = body[:s.maxBytes]
	}
	result.body = string(body)
	bodyless := len(body) == 0 && (received.StatusCode == http.StatusNoContent || received.StatusCode == http.StatusResetContent || w.method == http.MethodHead)
	if !result.truncated && !bodyless && isJSON(received.Header.Get("Content-Type"), body) {
		if err = json.Unmarshal(body, &result.body); err != nil {
			if upstreamStatusError(received.StatusCode) != nil {
				return result, retryableStatus(received.StatusCode), nil
			}
			return result, retryableStatus(received.StatusCode), failure("SF_UPSTREAM_PROTOCOL", "upstream returned invalid JSON", nil)
		}
	}
	return result, retryableStatus(received.StatusCode), nil
}

func retryableStatus(status int) bool {
	return status == http.StatusTooManyRequests || status >= 500
}

// Retry-After is a lower bound. A distant or overflowing value never becomes
// an immediate retry; the operation's existing deadline bounds the wait.
func retryAfterDelay(value string, now time.Time, fallback time.Duration) time.Duration {
	value = strings.TrimSpace(value)
	seconds, err := strconv.ParseUint(value, 10, 64)
	if err == nil {
		const maxDelay = time.Duration(1<<63 - 1)
		if seconds > uint64(maxDelay/time.Second) {
			return maxDelay
		}
		return max(fallback, time.Duration(seconds)*time.Second)
	}
	if err != nil && errors.Is(err, strconv.ErrRange) && !strings.HasPrefix(value, "-") {
		return time.Duration(1<<63 - 1)
	}
	if date, err := http.ParseTime(value); err == nil {
		return max(fallback, date.Sub(now))
	}
	return fallback
}
func transportError(err error) (*response, bool, error) {
	var safe *Error
	if errors.As(err, &safe) {
		return nil, false, safe
	}
	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || (errors.As(err, &netErr) && netErr.Timeout()) {
		return nil, true, failure("SF_UPSTREAM_TIMEOUT", "upstream request timed out", nil)
	}
	var connection *net.OpError
	retry := errors.As(err, &connection) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
	return nil, retry, failure("SF_UPSTREAM_HTTP", "upstream connection failed", nil)
}
func isJSON(contentType string, b []byte) bool {
	b = bytes.TrimSpace(b)
	return strings.Contains(strings.ToLower(contentType), "json") || bytes.HasPrefix(b, []byte{'{'}) || bytes.HasPrefix(b, []byte{'['})
}

// Dial failures and the outbound policy occur before an HTTP request can reach
// the device. Other transport errors retain uncertainty, including timeouts.
func requestMayHaveWritten(err error) bool {
	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || (errors.As(err, &netErr) && netErr.Timeout()) {
		return true
	}
	var safe *Error
	if errors.As(err, &safe) && safe.Code == "SF_EGRESS_DENIED" {
		return false
	}
	var connection *net.OpError
	return !errors.As(err, &connection) || connection.Op != "dial"
}
