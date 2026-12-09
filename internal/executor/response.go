package executor

import (
	"context"
	"fmt"
	"strings"

	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

func (e *Executor) invokePage(ctx context.Context, d Device, s *deviceState, o pkgspec.Operation, vars map[string]any, extra map[string]any) (result Result, reply *response, err error) {
	mayHaveWritten := false
	defer func() { result.MayHaveWritten = mayHaveWritten }()
	if o.Auth == "none" {
		isolated := *d.PackageRef
		isolated.Connector.Auth = pkgspec.Auth{Type: "none"}
		// Connector headers may contain credentials outside its auth block.
		// An operation that opts out must declare its own request headers.
		isolated.Connector.HTTP.Headers = nil
		d.PackageRef = &isolated
	}
	for attempt := 0; attempt < 2; attempt++ {
		used, err := e.prepareSession(ctx, d, s, vars)
		if err != nil {
			return Result{}, nil, err
		}
		params, err := e.value(ctx, expr.Request, o.Request.Params, vars, false)
		if err != nil {
			return Result{}, nil, err
		}
		vars["op"] = map[string]any{"params": params}
		w, err := e.build(ctx, s, o.Request, vars, expr.Request, d.PackageRef.Connector.HTTP.Headers, extra)
		if err != nil {
			return Result{}, nil, err
		}
		if err = e.authorizeWire(ctx, d, s, used, w, vars); err != nil {
			return Result{}, nil, err
		}
		received, err := e.send(ctx, s, w, o.Idempotent && attempt == 0)
		mayHaveWritten = mayHaveWritten || w.mayHaveWritten
		if err != nil {
			return Result{}, received, err
		}
		vars["resp"] = received.vars()
		statusError := upstreamStatusError(received.status)
		if statusError != nil && received.status != 401 && received.status != 403 {
			return Result{Status: received.status}, received, statusError
		}
		relogin, err := e.needsRelogin(ctx, d, vars)
		if err != nil && statusError != nil {
			return Result{Status: received.status}, received, statusError
		}
		if err != nil {
			return Result{}, received, err
		}
		if !relogin {
			result, err := e.mapResponse(ctx, o.Response, received, vars, s.maxBytes)
			return result, received, err
		}
		s.invalidate(used)
		if attempt == 1 {
			if err := upstreamStatusError(received.status); err != nil {
				return Result{Status: received.status}, received, err
			}
			return Result{Status: received.status}, received, failure("SF_UPSTREAM_AUTH", "upstream session rejected after one relogin", nil)
		}
	}
	panic("unreachable session loop")
}
func (e *Executor) prepareSession(ctx context.Context, d Device, s *deviceState, vars map[string]any) (*session, error) {
	if d.PackageRef.Connector.Auth.Type != "session" {
		return nil, nil
	}
	current, err := e.getSession(ctx, d, s, vars)
	if err != nil {
		return nil, err
	}
	vars["auth"] = current.values
	rememberSession(ctx, current.values)
	return current, nil
}
func (e *Executor) authorizeWire(ctx context.Context, d Device, s *deviceState, current *session, w *wireRequest, vars map[string]any) error {
	var err error
	if current != nil {
		err = e.applySession(ctx, d.PackageRef.Connector.Auth.Session, current, w, vars)
	} else {
		_, err = e.authenticate(ctx, d, s, w, vars)
	}
	// Basic credentials encode username and password together. Preserve the
	// concrete wire representation too, including upstream echoes without the
	// scheme prefix; raw-secret redaction alone cannot recognize that encoding.
	authorization := w.headers.Get("Authorization")
	rememberValues(ctx, authorization)
	if parts := strings.Fields(authorization); len(parts) == 2 {
		rememberValues(ctx, parts[1])
	}
	return err
}
func (e *Executor) needsRelogin(ctx context.Context, d Device, vars map[string]any) (bool, error) {
	a := d.PackageRef.Connector.Auth
	if a.Type != "session" || a.Session.ReloginWhen == "" {
		return false, nil
	}
	return e.predicate(ctx, expr.LoginResponse, a.Session.ReloginWhen, vars)
}
func (e *Executor) mapResponse(ctx context.Context, spec pkgspec.Response, response *response, vars map[string]any, maxBytes int64) (Result, error) {
	r := Result{Status: response.status, Truncated: response.truncated}
	if err := upstreamStatusError(response.status); err != nil {
		return r, err
	}
	success := response.status >= 200 && response.status < 300
	var err error
	if spec.Success != "" {
		success, err = e.predicate(ctx, expr.Response, spec.Success, vars)
		if err != nil {
			return r, err
		}
	}
	if !success {
		return r, e.upstreamError(ctx, spec, response, vars)
	}
	if spec.Decrypt != nil {
		response, err = e.decryptResponse(ctx, *spec.Decrypt, response, vars, maxBytes)
		if err != nil {
			return r, err
		}
		// Refresh resp so downstream response expressions and pagination.hasMore
		// evaluate against the decrypted envelope without ever seeing secret.*.
		vars["resp"] = response.vars()
	}

	r.Data = response.body
	if spec.Data != "" {
		r.Data, err = e.expression(ctx, expr.Response, spec.Data, vars)
		if err != nil {
			return r, err
		}
	}
	if spec.Items != "" {
		value, err := e.expression(ctx, expr.Response, spec.Items, vars)
		if err != nil {
			return r, err
		}
		var ok bool
		r.Items, ok = value.([]any)
		if !ok {
			return r, failure("SF_UPSTREAM_PROTOCOL", "response.items must be a list", nil)
		}
	}
	if spec.Total != "" {
		value, err := e.expression(ctx, expr.Response, spec.Total, vars)
		if err != nil {
			return r, err
		}
		r.Total, err = responseTotal(value)
		if err != nil {
			return r, err
		}

	}
	return r, nil
}

// HTTP status is authoritative even when an error body is malformed or its
// shape differs from the success envelope. Never expose that body to callers.
func upstreamStatusError(status int) error {
	code, message := "", ""
	switch {
	case status == 401 || status == 403:
		code, message = "SF_UPSTREAM_FORBIDDEN", "Device refused access: insufficient permission or module license"
	case status == 404:
		code, message = "SF_UPSTREAM_NOT_FOUND", "Device does not support this endpoint: version or deployment differs"
	case status >= 500:
		code, message = "SF_UPSTREAM_UNAVAILABLE", "Device service is unavailable"
	default:
		return nil
	}
	return failure(code, message, map[string]any{"status": status})
}
func paginationParams(p *pkgspec.Pagination, page, size int, cursor string) map[string]any {
	if p == nil {
		return nil
	}
	out := map[string]any{}
	key := p.LimitParam
	if key == "" {
		key = "limit"
	}
	out[key] = size
	switch p.Type {
	case "offset":
		key = p.OffsetParam
		if key == "" {
			key = "offset"
		}
		out[key] = page * p.PageSize
	case "page":
		key = p.PageParam
		if key == "" {
			key = "page"
		}
		start := p.StartPage
		if start == 0 {
			start = 1
		}
		out[key] = start + page
	case "cursor":
		key = p.CursorParam
		if key == "" {
			key = "cursor"
		}
		out[key] = cursor
	}
	return out
}
func (e *Executor) pages(ctx context.Context, d Device, s *deviceState, o pkgspec.Operation, vars map[string]any, limit int) (Result, error) {
	maxPages := 1
	pageSize := 100
	var pagination *pkgspec.Pagination
	if o.Pagination != nil {
		copy := *o.Pagination
		pagination = &copy
		if copy.PageSize > 0 {
			pageSize = copy.PageSize
		}
		pagination.PageSize = pageSize
		maxPages = copy.MaxPages
		if maxPages <= 0 {
			maxPages = 50
		}
	}
	explicitMore := pagination != nil && pagination.HasMore != ""
	var result Result
	items := []any{}
	cursor := ""
	seen := map[string]bool{}
	for page := 0; page < maxPages; page++ {
		size := pageSize
		if limit > 0 && limit-len(items) < size && !explicitMore {
			size = limit - len(items)
		}
		extra := paginationParams(pagination, page, size, cursor)
		setPaginationInput(vars, extra)
		if pagination != nil && pagination.In == "body" {
			extra = nil
		}
		r, _, err := e.invokePage(ctx, d, s, o, vars, extra)
		r.MayHaveWritten = r.MayHaveWritten || result.MayHaveWritten
		if err != nil {
			return r, err
		}
		r.Pages = page + 1
		result = r
		count := len(r.Items)
		remaining := count
		if limit > 0 && len(items)+remaining > limit {
			remaining = limit - len(items)
		}
		items = append(items, r.Items[:remaining]...)
		result.Items = items
		more := pagination != nil && count > 0 && (o.Response.Total == "" || int64(len(items)) < r.Total)
		if explicitMore {
			more, err = e.predicate(ctx, expr.Response, pagination.HasMore, vars)
			if err != nil {
				return result, err
			}
		}
		if count > remaining || (more && limit > 0 && len(items) >= limit) {
			result.Truncated = true
		}
		if !more || (limit > 0 && len(items) >= limit) {
			return result, nil
		}
		if !explicitMore || (pagination != nil && pagination.Type == "cursor") {
			next, done, err := e.nextPage(ctx, pagination, vars, cursor, count, size, seen)
			if err != nil || done {
				return result, err
			}
			cursor = next
		}

		if page+1 == maxPages {
			result.Truncated = true
		}
	}
	return result, nil
}

func (e *Executor) upstreamError(ctx context.Context, spec pkgspec.Response, received *response, vars map[string]any) error {
	details := map[string]any{"status": received.status}
	for key, source := range spec.Error {
		value, err := e.expression(ctx, expr.Response, source, vars)
		if err != nil {
			return err
		}
		details[key] = value
	}
	code := "SF_UPSTREAM_ERROR"
	if received.status < 200 || received.status >= 300 {
		code = "SF_UPSTREAM_HTTP"
	}
	return failure(code, "upstream operation failed", details)
}
func responseTotal(value any) (int64, error) {
	var result int64
	switch n := value.(type) {
	case int64:
		result = n
	case float64:
		if n != float64(int64(n)) {
			return 0, failure("SF_UPSTREAM_PROTOCOL", "response.total must be an integer", nil)
		}
		result = int64(n)
	default:
		return 0, failure("SF_UPSTREAM_PROTOCOL", "response.total must be an integer", nil)
	}
	if result < 0 {
		return 0, failure("SF_UPSTREAM_PROTOCOL", "response.total must be nonnegative", nil)
	}
	return result, nil
}
func (e *Executor) nextPage(ctx context.Context, p *pkgspec.Pagination, vars map[string]any, cursor string, count, size int, seen map[string]bool) (string, bool, error) {
	if p.Type != "cursor" {
		return cursor, count < size, nil
	}
	value, err := e.expression(ctx, expr.Response, p.NextCursor, vars)
	if err != nil {
		return "", false, err
	}
	if value == nil || fmt.Sprint(value) == "" {
		return "", true, nil
	}
	next := fmt.Sprint(value)
	if seen[next] {
		return "", false, failure("SF_UPSTREAM_PROTOCOL", "pagination cursor did not advance", nil)
	}
	seen[next] = true
	return next, false, nil
}

func setPaginationInput(vars map[string]any, params map[string]any) {
	if len(params) == 0 {
		return
	}
	original, _ := vars["input"].(map[string]any)
	input := map[string]any{}
	for k, v := range original {
		input[k] = v
	}
	for k, v := range params {
		input[k] = v
	}
	vars["input"] = input
}
