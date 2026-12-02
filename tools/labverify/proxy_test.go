package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestProxyRequiresExactOriginAndNeverFollowsRedirect(t *testing.T) {
	hits := 0
	denied := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits++; w.WriteHeader(204) }))
	defer denied.Close()
	allowed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, denied.URL, 302) }))
	defer allowed.Close()
	guard, err := newOutbound([]string{allowed.URL})
	require.NoError(t, err)
	proxy := httptest.NewServer(guard)
	defer proxy.Close()
	u, _ := url.Parse(proxy.URL)
	client := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(u)}, Timeout: time.Second * 5}
	defer client.CloseIdleConnections()
	for _, address := range []string{denied.URL, allowed.URL} {
		response, err := client.Get(address)
		require.NoError(t, err)
		_, _ = io.Copy(io.Discard, response.Body)
		response.Body.Close()
		require.Equal(t, 403, response.StatusCode)
	}
	require.Zero(t, hits)
}

func TestAllowlistRejectsReservedAndAmbiguousOrigins(t *testing.T) {
	for _, origins := range [][]string{nil, {"http://127.0.0.1:08080"}, {"http://127.0.0.1:08083"}, {"http://127.0.0.1:0"}, {"http://127.0.0.1:65536"}, {"http://127.0.0.1:8080"}, {"http://localhost:8083"}, {"http://example.invalid:1234"}, {"http://127.0.0.1:1234/path"}, {"http://fake:secret@127.0.0.1:1234"}} {
		_, err := newOutbound(origins)
		require.Error(t, err)
		require.NotContains(t, err.Error(), "secret")
	}
}

func TestProxySerializesRequestsAtTwoPerSecond(t *testing.T) {
	var arrivals []time.Time
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		arrivals = append(arrivals, time.Now())
		w.WriteHeader(204)
	}))
	defer upstream.Close()
	guard, err := newOutbound([]string{upstream.URL})
	require.NoError(t, err)
	for i := 0; i < 3; i++ {
		r, _ := http.NewRequestWithContext(context.Background(), "POST", upstream.URL, nil)
		w := httptest.NewRecorder()
		guard.ServeHTTP(w, r)
		require.Equal(t, 204, w.Code)
	}
	require.Len(t, arrivals, 3)
	require.GreaterOrEqual(t, arrivals[2].Sub(arrivals[0]), time.Second)
}
