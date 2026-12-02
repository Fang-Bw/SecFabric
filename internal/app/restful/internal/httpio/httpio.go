// Package httpio owns the HTTP boundary: safe errors, metadata and strict input.
package httpio

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/executor"
)

type exchangeKey struct{}
type exchange struct {
	request *http.Request
	writer  http.ResponseWriter
	raw     map[string]json.RawMessage
}

func WithExchange(r *http.Request, w http.ResponseWriter) *http.Request {
	e := &exchange{request: r, writer: w}
	return r.WithContext(context.WithValue(r.Context(), exchangeKey{}, e))
}
func RawField(ctx context.Context, key string) string {
	e, _ := ctx.Value(exchangeKey{}).(*exchange)
	if e == nil {
		return ""
	}
	return string(e.raw[key])
}
func Cookie(ctx context.Context, value string, expiry time.Time, secure bool) {
	e, _ := ctx.Value(exchangeKey{}).(*exchange)
	if e == nil {
		return
	}
	c := &http.Cookie{Name: "sf_session", Value: value, Path: "/", HttpOnly: true, Secure: secure, SameSite: http.SameSiteStrictMode, Expires: expiry}
	if value == "" {
		c.MaxAge = -1
		c.Expires = time.Unix(1, 0)
	}
	http.SetCookie(e.writer, c)
}
func JSON(w http.ResponseWriter, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		Error(context.Background(), w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(append(data, '\n'))
}
func Error(ctx context.Context, w http.ResponseWriter, err error) {
	var upstream *executor.Error
	if errors.As(err, &upstream) {
		status := 502
		if upstream.Code == "SF_MUTATION_REQUIRES_CHANGE" {
			status = 409
		}
		if upstream.Code == "SF_INPUT_INVALID" {
			status = 400
		}
		err = &auth.Error{Status: status, Code: upstream.Code, Message: upstream.Message, Details: upstream.Details}
	}
	var safe *auth.Error
	if !errors.As(auth.SafeError(err), &safe) {
		safe = &auth.Error{Code: "SF_INTERNAL", Message: "Internal server error", Status: 500}
	}
	details := safe.Details
	if details == nil {
		details = map[string]any{}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(safe.Status)
	_ = json.NewEncoder(w).Encode(struct {
		Code      string         `json:"code"`
		Message   string         `json:"message"`
		Details   map[string]any `json:"details"`
		RequestID string         `json:"requestId"`
	}{safe.Code, safe.Message, details, auth.RequestInfoFromContext(ctx).RequestID})
}
func StatusError(status int, code, message string) error {
	return &auth.Error{Status: status, Code: code, Message: message}
}
