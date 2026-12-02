package executor

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"unicode/utf8"
)

type redactionKey struct{}

// Each invocation owns its scope; cached sessions are immutable and may be
// shared, but credentials collected for redaction never cross invocations.
type redactionScope struct {
	sessions []any
}

func rememberSession(ctx context.Context, values map[string]any) {
	rememberValues(ctx, values)
}

func rememberValues(ctx context.Context, values ...any) {
	if scope, ok := ctx.Value(redactionKey{}).(*redactionScope); ok {
		scope.sessions = append(scope.sessions, values...)
	}
}

type Error struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details"`
}

func (e *Error) Error() string {
	b, _ := json.Marshal(e.Details)
	return fmt.Sprintf("%s: %s %s", e.Code, e.Message, b)
}
func failure(code, message string, details map[string]any) *Error {
	if details == nil {
		details = map[string]any{}
	}
	return &Error{code, message, details}
}
func secretStrings(v any) []string {
	out := []string{}
	switch x := v.(type) {
	case string:
		if x != "" {
			out = append(out, x)
		}
		// Retain credential wire encodings too: an upstream may echo form/XML
		// payloads without decoding their percent escapes or character entities.
		if encoded := url.QueryEscape(x); encoded != x {
			out = append(out, encoded)
		}
		var escaped strings.Builder
		_ = xml.EscapeText(&escaped, []byte(x))
		if encoded := escaped.String(); encoded != x {
			out = append(out, encoded)
		}
		// HTTP header serialization removes surrounding optional whitespace.
		// Keep that wire representation secret as well as the original value.
		if normalized := strings.Trim(x, " \t"); normalized != "" && normalized != x {
			out = append(out, normalized)
		}
		// A complete Cookie credential also changes at internal delimiters.
		if normalized := normalizeCookieHeader(x); normalized != "" && normalized != x {
			out = append(out, normalized)
		}
	case map[string]any:
		for _, v := range x {
			out = append(out, secretStrings(v)...)
		}
	case []any:
		for _, v := range x {
			out = append(out, secretStrings(v)...)
		}
	case map[string]string:
		for _, v := range x {
			out = append(out, secretStrings(v)...)
		}
	}
	return out
}
func Redact(v any, secrets map[string]any) any {
	return newRedactor(secrets, false).value(v)
}

type redactor struct {
	exact      map[string]bool
	substrings *strings.Replacer
	changed    bool
}

func newRedactor(secrets map[string]any, structured bool) *redactor {
	values := secretStrings(secrets)
	sort.Slice(values, func(i, j int) bool {
		if len(values[i]) == len(values[j]) {
			return values[i] < values[j]
		}
		return len(values[i]) > len(values[j])
	})
	r := &redactor{exact: map[string]bool{}}
	pairs := []string{}
	for _, value := range values {
		if r.exact[value] {
			continue
		}
		r.exact[value] = true
		if !structured || utf8.RuneCountInString(value) >= 6 {
			pairs = append(pairs, value, "***")
		}
	}
	r.substrings = strings.NewReplacer(pairs...)
	return r
}

func (r *redactor) text(s string) string {
	if r.exact[s] {
		r.changed = true
		return "***"
	}
	// Replace against the original text once, without matching an inserted
	// mask as another secret (for example a password containing '*').
	out := r.substrings.Replace(s)
	r.changed = r.changed || out != s
	return out
}

func (r *redactor) value(v any) any {
	switch x := v.(type) {
	case string:
		return r.text(x)
	case map[string]any:
		out := map[string]any{}
		for k, v := range x {
			out[r.text(k)] = r.value(v)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, v := range x {
			out[i] = r.value(v)
		}
		return out
	default:
		return v
	}
}
func redactError(err error, secrets map[string]any) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return failure("SF_UPSTREAM_TIMEOUT", "Device call context expired", nil)
	}
	var safe *Error
	if errors.As(err, &safe) {
		return failure(safe.Code, Redact(safe.Message, secrets).(string), Redact(safe.Details, secrets).(map[string]any))
	}
	code := "SF_EXPR_EVAL"
	if strings.Contains(err.Error(), "SF_EXPR_LIMIT") {
		code = "SF_EXPR_LIMIT"
	}
	return failure(code, Redact(err.Error(), secrets).(string), nil)
}
func redactResult(r Result, s map[string]any) Result {
	redactor := newRedactor(s, true)
	r.Data = redactor.value(r.Data)
	if r.Items != nil {
		r.Items = redactor.value(r.Items).([]any)
	}
	r.Redacted = r.Redacted || redactor.changed
	return r
}
