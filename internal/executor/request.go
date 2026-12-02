package executor

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"golang.org/x/net/http/httpguts"
)

type wireRequest struct {
	mayHaveWritten      bool
	disableCompression  bool
	method, path, query string
	url                 *url.URL
	headers             http.Header
	body                []byte
}

var schemePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)

func (e *Executor) build(ctx context.Context, state *deviceState, r pkgspec.Request, vars map[string]any, stage expr.Stage, headers map[string]any, extra map[string]any) (*wireRequest, error) {
	method, err := e.text(ctx, stage, r.Method, vars, false)
	if err != nil {
		return nil, err
	}
	path, err := e.text(ctx, stage, r.Path, vars, true)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(path, "//") || schemePattern.MatchString(path) || strings.Contains(path, "://") || strings.ContainsAny(path, "?#\\\r\n") {
		return nil, failure("SF_EGRESS_DENIED", "request path must remain on the device origin", nil)
	}
	u := *state.base
	escaped := strings.TrimRight(u.EscapedPath(), "/") + "/" + strings.TrimLeft(path, "/")
	decoded, err := url.PathUnescape(escaped)
	if err != nil {
		return nil, failure("SF_EGRESS_DENIED", "invalid path escaping", nil)
	}
	u.Path = decoded
	u.RawPath = escaped
	query, err := e.query(ctx, stage, r.Query, vars)
	if err != nil {
		return nil, err
	}
	for k, v := range extra {
		query.Set(k, fmt.Sprint(v))
	}
	u.RawQuery = query.Encode()
	data, contentType, err := e.encodeBody(ctx, stage, r, vars)
	if err != nil {
		return nil, err
	}
	w := &wireRequest{method: method, path: u.EscapedPath(), query: u.RawQuery, url: &u, headers: http.Header{}, body: data}
	if data != nil {
		w.headers.Set("Content-Type", contentType)
	}
	for _, values := range []map[string]any{headers, r.Headers} {
		disableCompression, err := e.optionalHeaders(ctx, stage, values, vars, w.headers, r.OptionalHeaders)
		if err != nil {
			return nil, err
		}
		w.disableCompression = w.disableCompression || disableCompression
	}
	return w, nil
}
func (e *Executor) query(ctx context.Context, stage expr.Stage, query map[string]any, vars map[string]any) (url.Values, error) {
	out := url.Values{}
	if query == nil {
		return out, nil
	}
	value, err := e.value(ctx, stage, query, vars, false)
	if err != nil {
		return nil, err
	}
	resolved, ok := value.(map[string]any)
	if !ok {
		return nil, failure("SF_EXPR_EVAL", "query expression must produce an object", nil)
	}
	for k, v := range resolved {
		if v != nil {
			addQueryValue(out, k, v)
		}
	}
	return out, nil
}
func (e *Executor) headers(ctx context.Context, stage expr.Stage, headers map[string]any, vars map[string]any, out http.Header) error {
	_, err := e.optionalHeaders(ctx, stage, headers, vars, out, nil)
	return err
}

func (e *Executor) optionalHeaders(ctx context.Context, stage expr.Stage, headers map[string]any, vars map[string]any, out http.Header, optional []string) (bool, error) {
	disableCompression := false
	for k, v := range headers {
		value, err := e.text(ctx, stage, v, vars, false)
		if err != nil {
			return false, err
		}
		if err := setRequestHeader(out, k, value); err != nil {
			return false, err
		}
		if value == "" && slices.ContainsFunc(optional, func(name string) bool { return strings.EqualFold(name, k) }) {
			out.Del(k)
			if strings.EqualFold(k, "User-Agent") {
				out.Set(k, "") // Suppress Go's default; requestVars omits this sentinel.
			}
			disableCompression = disableCompression || strings.EqualFold(k, "Accept-Encoding")
		}
	}
	return disableCompression, nil
}

// setRequestHeader is the common boundary for package and authentication
// headers. Reject fields that Go ignores or rewrites across HTTP/1 and HTTP/2.
func setRequestHeader(out http.Header, name, value string) error {
	if !httpguts.ValidHeaderFieldName(name) {
		return failure("SF_UPSTREAM_PROTOCOL", "invalid HTTP request header name", nil)
	}
	switch strings.ToLower(name) {
	case "proxy-authorization", "host", "content-length", "transfer-encoding", "trailer", "connection", "proxy-connection", "keep-alive", "upgrade":
		return failure("SF_UPSTREAM_PROTOCOL", "request header is controlled by HTTP transport", map[string]any{"header": http.CanonicalHeaderKey(name)})
	}
	if !httpguts.ValidHeaderFieldValue(value) {
		return failure("SF_UPSTREAM_PROTOCOL", "invalid HTTP request header value", nil)
	}
	// HTTP/1 removes surrounding SP/HTAB when writing values. Normalize before
	// signing so both HTTP versions send the exact value visible to CEL.
	value = strings.Trim(value, " \t")
	if strings.EqualFold(name, "Cookie") {
		value = normalizeCookieHeader(value)
	}
	if value == "" && (strings.EqualFold(name, "Cookie") || strings.EqualFold(name, "Accept-Encoding")) {
		out.Del(name)
		return nil
	}
	out.Set(name, value)
	return nil
}

func normalizeCookieHeader(value string) string {
	// HTTP/2 splits Cookie at semicolons and receivers rejoin with "; ".
	// Normalize delimiters before signing; leave each cookie pair intact.
	pairs := []string{}
	for _, part := range strings.Split(value, ";") {
		if pair := strings.Trim(part, " \t"); pair != "" {
			pairs = append(pairs, pair)
		}
	}
	return strings.Join(pairs, "; ")
}

func requestVars(w *wireRequest) map[string]any {
	headers := map[string]any{}
	names := make([]string, 0, len(w.headers))
	for key, values := range w.headers {
		if strings.EqualFold(key, "User-Agent") && (len(values) == 0 || values[0] == "") {
			continue // An explicit empty value suppresses the transport default.
		}
		name := strings.ToLower(key)
		headers[name] = strings.Join(values, ", ")
		names = append(names, name)
	}
	sort.Strings(names)
	return map[string]any{"method": w.method, "path": w.path, "query": w.query, "queryKeyValues": queryKeyValues(w.url.Query()), "bodyText": string(w.body), "host": requestHost(w.url), "headers": headers, "headerNames": names}
}

// queryKeyValues joins decoded keys and values in natural key order, preserving
// repeated values in wire order. It is computed after pagination is applied.
func queryKeyValues(query url.Values) string {
	keys := make([]string, 0, len(query))
	for key := range query {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var out strings.Builder
	for _, key := range keys {
		for _, value := range query[key] {
			out.WriteString(key)
			out.WriteString(value)
		}
	}
	return out.String()
}

func requestHost(u *url.URL) string {
	host := u.Host
	if ascii, err := httpguts.PunycodeHostPort(host); err == nil {
		host = ascii
	}
	// HTTP Host retains IPv6 brackets and an explicit port, but excludes the
	// local zone identifier, matching net/http's wire representation.
	if strings.HasPrefix(host, "[") {
		zone, end := strings.LastIndexByte(host, '%'), strings.LastIndexByte(host, ']')
		if zone > 0 && end > zone {
			host = host[:zone] + host[end:]
		}
	}
	return host
}

func addQueryValue(out url.Values, key string, value any) {
	if list, ok := value.([]any); ok {
		for _, item := range list {
			if item == nil {
				continue
			}
			out.Add(key, fmt.Sprint(item))
		}
		return
	}
	out.Set(key, fmt.Sprint(value))
}
