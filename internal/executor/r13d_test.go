package executor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

func TestRateWaitAndCancellation(t *testing.T) {
	s := &deviceState{limiter: rate.NewLimiter(20, 1), sem: make(chan struct{}, 1)}
	start := time.Now()
	require.NoError(t, s.acquire(context.Background()))
	<-s.sem
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	require.NoError(t, s.acquire(ctx))
	require.GreaterOrEqual(t, time.Since(start), 40*time.Millisecond)
	<-s.sem
	// Use a fresh, slow bucket so scheduling pauses cannot refill it between
	// the successful wait above and this separate deadline-rejection check.
	s.limiter = rate.NewLimiter(0.01, 1)
	require.True(t, s.limiter.Allow())
	short, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	require.ErrorContains(t, s.acquire(short), "SF_RATE_LIMITED")
	canceled, done := context.WithCancel(context.Background())
	done()
	require.ErrorContains(t, s.acquire(canceled), "SF_UPSTREAM_TIMEOUT")
}

func TestDeviceHTTPStatusClassification(t *testing.T) {
	for status, code := range map[int]string{401: "SF_UPSTREAM_FORBIDDEN", 403: "SF_UPSTREAM_FORBIDDEN", 404: "SF_UPSTREAM_NOT_FOUND", 500: "SF_UPSTREAM_UNAVAILABLE", 503: "SF_UPSTREAM_UNAVAILABLE"} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(status)
				_, _ = w.Write([]byte("invalid and private upstream data"))
			}))
			defer s.Close()
			e := engine()
			defer e.Close()
			_, err := e.Invoke(context.Background(), testDevice(testPackage(pkgspec.Auth{Type: "none"}), s.URL), "test.read", nil)
			require.ErrorContains(t, err, code)
			require.NotContains(t, err.Error(), "private")
		})
	}
}

func TestLoginHTTPFailureKeepsDeviceClassification(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(403) }))
	defer s.Close()
	e := engine()
	defer e.Close()
	_, err := e.Invoke(context.Background(), testDevice(testPackage(sessionAuth()), s.URL), "test.read", nil)
	require.ErrorContains(t, err, "SF_UPSTREAM_FORBIDDEN")
}

func TestSessionErrorEnvelopeKeepsHTTPClassification(t *testing.T) {
	for status, code := range map[int]string{401: "SF_UPSTREAM_FORBIDDEN", 404: "SF_UPSTREAM_NOT_FOUND", 503: "SF_UPSTREAM_UNAVAILABLE"} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.URL.Path == "/login" {
					_, _ = w.Write([]byte(`{"code":0,"token":"fake-token","expires":3600}`))
					return
				}
				w.WriteHeader(status)
				_, _ = w.Write([]byte(`{"different":"fake-private-value"}`))
			}))
			defer s.Close()
			auth := sessionAuth()
			auth.Session.ReloginWhen = "resp.body.code == 401"
			e := engine()
			defer e.Close()
			_, err := e.Invoke(context.Background(), testDevice(testPackage(auth), s.URL), "test.read", nil)
			require.ErrorContains(t, err, code)
			require.NotContains(t, err.Error(), "fake-private-value")
		})
	}
}
