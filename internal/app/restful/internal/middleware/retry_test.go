package middleware

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRetryAfterTracksLimiterRefill(t *testing.T) {
	for _, burst := range []int{10, 5} {
		t.Run(strconv.Itoa(burst), func(t *testing.T) {
			now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			g := New(nil)
			g.login = newLimiter(2, burst, time.Minute, func() time.Time { return now })
			handler := g.ForRoute("POST", "/api/v1/auth/login", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))
			request := func(ip string) *httptest.ResponseRecorder {
				r := httptest.NewRequest("POST", "/api/v1/auth/login", nil)
				r.Header.Set("Content-Type", "application/json")
				r.RemoteAddr = ip + ":1234"
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, r)
				return w
			}
			for range burst {
				require.Equal(t, 204, request("127.0.0.1").Code)
			}
			period := time.Minute / time.Duration(burst)
			w := request("127.0.0.1")
			require.Equal(t, 429, w.Code)
			require.Equal(t, strconv.Itoa(int(period/time.Second)), w.Header().Get("Retry-After"))
			now = now.Add(period - 100*time.Millisecond)
			w = request("127.0.0.1")
			require.Equal(t, "1", w.Header().Get("Retry-After"))
			now = now.Add(100 * time.Millisecond)
			require.Equal(t, 204, request("127.0.0.1").Code, "rejected requests must not reserve future tokens")
			require.Equal(t, 204, request("127.0.0.2").Code)
			w = request("127.0.0.3")
			require.Equal(t, 429, w.Code)
			require.Equal(t, "60", w.Header().Get("Retry-After"), "full key map waits for its earliest entry expiry")
			now = now.Add(time.Minute)
			require.Equal(t, 204, request("127.0.0.3").Code, "refilled idle entries release capacity after period")
		})
	}
}
