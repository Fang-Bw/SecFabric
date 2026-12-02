package middleware

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/zeromicro/go-zero/core/logx"
)

func TestPanicLogsSafeDiagnosticAndSingleResponse(t *testing.T) {
	var logs bytes.Buffer
	previous := logx.Reset()
	logx.SetWriter(logx.NewWriter(&logs))
	t.Cleanup(func() { logx.SetWriter(previous) })
	for _, committed := range []bool{false, true} {
		logs.Reset()
		handler := Base(New(nil).ForRoute("GET", "/healthz", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if committed {
				w.WriteHeader(http.StatusAccepted)
				_, _ = w.Write([]byte("accepted"))
			}
			panic("fake-body-password")
		})))
		request := httptest.NewRequest("GET", "/healthz?secret=fake-query-secret", strings.NewReader(`{"password":"fake-body-password"}`))
		request.Header.Set("X-Request-ID", "panic-test-request")
		request.Header.Set("Cookie", "sf_session=fake-cookie-secret")
		request.Header.Set("Authorization", "Bearer fake-bearer-secret")
		writer := &countedWriter{ResponseRecorder: httptest.NewRecorder()}
		handler.ServeHTTP(writer, request)
		if committed {
			require.Equal(t, http.StatusAccepted, writer.Code)
			require.Equal(t, "accepted", writer.Body.String())
		} else {
			require.Equal(t, http.StatusInternalServerError, writer.Code)
			require.Contains(t, writer.Body.String(), `"code":"SF_INTERNAL"`)
		}
		require.Equal(t, 1, writer.headers)
		output := logs.String()
		for _, expected := range []string{"panic-test-request", "runtime/debug.Stack", "GET", "/healthz", "panic"} {
			require.Contains(t, output, expected)
		}
		for _, secret := range []string{"fake-body-password", "fake-query-secret", "fake-cookie-secret", "fake-bearer-secret"} {
			require.NotContains(t, output, secret)
		}
	}
}

type countedWriter struct {
	*httptest.ResponseRecorder
	headers int
}

func (w *countedWriter) WriteHeader(status int) { w.headers++; w.ResponseRecorder.WriteHeader(status) }
