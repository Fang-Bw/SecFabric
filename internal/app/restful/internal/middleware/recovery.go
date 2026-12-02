package middleware

import (
	"context"
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/JimWen/secfabric/internal/app/restful/internal/httpio"
	"github.com/zeromicro/go-zero/core/logx"
)

type routeKey struct{}
type routeInfo struct{ method, path string }

type responseState struct {
	http.ResponseWriter
	committed bool
}

func (w *responseState) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *responseState) WriteHeader(status int) {
	if w.committed {
		return
	}
	if status >= 200 || status == http.StatusSwitchingProtocols {
		w.committed = true
	}
	w.ResponseWriter.WriteHeader(status)
}
func (w *responseState) Write(body []byte) (int, error) {
	if !w.committed {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}
func (w *responseState) FlushError() error {
	if !w.committed {
		w.WriteHeader(http.StatusOK)
	}
	return http.NewResponseController(w.ResponseWriter).Flush()
}

func recoverRequest(ctx context.Context, w *responseState, route *routeInfo, requestID string) {
	value := recover()
	if value == nil {
		return
	}
	// A panic payload may be a password, request body, or error containing secrets.
	// Never invoke its String/Error method. Only type and stack are safe diagnostics.
	logx.Errorw("request panic",
		logx.Field("requestId", requestID), logx.Field("method", route.method),
		logx.Field("route", route.path), logx.Field("panicType", fmt.Sprintf("%T", value)),
		logx.Field("panicValue", "[redacted]"), logx.Field("stack", string(debug.Stack())))
	if !w.committed {
		httpio.Error(ctx, w, httpio.StatusError(500, "SF_INTERNAL", "Internal server error"))
	}
}
