package executor

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

func (e *Executor) authenticate(ctx context.Context, d Device, s *deviceState, w *wireRequest, vars map[string]any) (*session, error) {
	a := d.PackageRef.Connector.Auth
	switch a.Type {
	case "", "none":
		return nil, nil
	case "basic":
		username, err := e.text(ctx, expr.Authentication, a.Basic.Username, vars, false)
		if err != nil {
			return nil, err
		}
		password, err := e.text(ctx, expr.Authentication, a.Basic.Password, vars, false)
		if err != nil {
			return nil, err
		}
		r := &http.Request{Header: http.Header{}}
		r.SetBasicAuth(username, password)
		return nil, setRequestHeader(w.headers, "Authorization", r.Header.Get("Authorization"))
	case "bearer":
		token, err := e.text(ctx, expr.Authentication, a.Bearer.Token, vars, false)
		if err != nil {
			return nil, err
		}
		return nil, setRequestHeader(w.headers, "Authorization", "Bearer "+token)
	case "apikey":
		value, err := e.text(ctx, expr.Authentication, a.APIKey.Value, vars, false)
		if err != nil {
			return nil, err
		}
		if a.APIKey.In == "query" {
			q := w.url.Query()
			q.Set(a.APIKey.Name, value)
			w.query = q.Encode()
			w.url.RawQuery = w.query
		} else {
			return nil, setRequestHeader(w.headers, a.APIKey.Name, value)
		}
	case "sign":
		return nil, e.sign(ctx, a.Sign, w, vars)
	case "session":
		current, err := e.getSession(ctx, d, s, vars)
		if err != nil {
			return nil, err
		}
		return current, e.applySession(ctx, a.Session, current, w, vars)

	default:
		return nil, failure("SF_UPSTREAM_AUTH", "unsupported authentication strategy", nil)
	}
	return nil, nil
}
func (e *Executor) sign(ctx context.Context, sign pkgspec.SignAuth, w *wireRequest, vars map[string]any) error {
	vars["request"] = requestVars(w)
	temporary := map[string]any{}
	vars["vars"] = temporary
	for _, variable := range sign.Vars {
		v, err := e.expression(ctx, expr.Signature, variable.Expr, vars)
		if err != nil {
			return err
		}
		temporary[variable.Name] = v
	}
	return e.headers(ctx, expr.Signature, sign.Headers, vars, w.headers)
}

type loginResult struct {
	current *session
	secrets []any
	err     error
}

func (e *Executor) getSession(ctx context.Context, d Device, s *deviceState, vars map[string]any) (*session, error) {
	if condition := d.PackageRef.Connector.Auth.Session.SkipIf; condition != "" {
		skip, err := e.predicate(ctx, expr.Authentication, condition, vars)
		if err != nil {
			return nil, err
		}
		if skip {
			return &session{values: map[string]any{}}, nil
		}
	}
	if current := s.current(e.expr.Now()); current != nil {
		rememberValues(ctx, current.redactions...)
		return current, nil
	}
	ch := s.login.DoChan("login", func() (any, error) {
		if current := s.current(e.expr.Now()); current != nil {
			return loginResult{current: current, secrets: current.redactions}, nil
		}
		// The shared login owns its activation, redaction scope, and timeout.
		// Canceling one waiter must neither race extraction nor abort login for
		// other concurrent callers.
		scope := &redactionScope{}
		attemptTimeout := s.client.Timeout
		if attemptTimeout <= 0 {
			attemptTimeout = 30 * time.Second
		}
		steps := len(d.PackageRef.Connector.Auth.Session.Before) + 1
		if steps > pkgspec.MaxSessionBefore+1 {
			steps = pkgspec.MaxSessionBefore + 1
		}
		loginCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Duration(steps)*attemptTimeout)
		defer cancel()
		loginCtx = context.WithValue(loginCtx, redactionKey{}, scope)
		current, err := e.login(loginCtx, d, s, maps.Clone(vars))
		if err == nil {
			current.redactions = scope.sessions
			s.mu.Lock()
			s.session = current
			s.mu.Unlock()
		}
		return loginResult{current: current, secrets: scope.sessions, err: err}, nil
	})
	select {
	case result := <-ch:
		attempt := result.Val.(loginResult)
		rememberValues(ctx, attempt.secrets...)
		return attempt.current, attempt.err
	case <-ctx.Done():
		return nil, failure("SF_UPSTREAM_TIMEOUT", "session login deadline exceeded", nil)
	}
}
func (s *deviceState) current(now time.Time) *session {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.session != nil && now.Before(s.session.expires) {
		return s.session
	}
	return nil
}
func (s *deviceState) invalidate(used *session) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.session == used {
		s.session = nil
	}
}
func (e *Executor) login(ctx context.Context, d Device, state *deviceState, vars map[string]any) (*session, error) {
	a := d.PackageRef.Connector.Auth.Session
	if len(a.Before) > pkgspec.MaxSessionBefore {
		return nil, failure("SF_UPSTREAM_AUTH", "too many session preflight requests", nil)
	}
	values := map[string]any{}
	vars["auth"] = values
	for _, before := range a.Before {
		if err := e.loginStep(ctx, d, state, before, vars, values); err != nil {
			return nil, err
		}
	}
	if err := e.loginStep(ctx, d, state, a.Login, vars, values); err != nil {
		return nil, err
	}
	ttl := 20 * time.Minute
	if a.TTL != "" {
		var err error
		ttl, err = time.ParseDuration(a.TTL)
		if err != nil || ttl <= 0 {
			return nil, failure("SF_UPSTREAM_AUTH", "invalid session ttl", nil)
		}
	}
	return &session{values: values, expires: e.expr.Now().Add(ttl)}, nil
}

func (e *Executor) loginStep(ctx context.Context, d Device, state *deviceState, step pkgspec.LoginRequest, vars, auth map[string]any) error {
	w, err := e.build(ctx, state, step.Request, vars, expr.Authentication, d.PackageRef.Connector.HTTP.Headers, nil)
	if err != nil {
		return err
	}
	response, err := e.send(ctx, state, w, false)
	if err != nil {
		return err
	}
	activation := map[string]any{"config": vars["config"], "auth": auth, "resp": response.vars(), "now": vars["now"]}
	if err := upstreamStatusError(response.status); err != nil {
		return err
	}
	success := response.status >= 200 && response.status < 300
	if step.Success != "" {
		success, err = e.predicate(ctx, expr.LoginResponse, step.Success, activation)
		if err != nil {
			return loginResponseError(err)
		}
	}
	if !success {
		return failure("SF_UPSTREAM_AUTH", "upstream login rejected", nil)
	}
	values := map[string]any{}
	for key, source := range step.Extract {
		value, err := e.expression(ctx, expr.LoginResponse, source, activation)
		if err != nil {
			return loginResponseError(err)
		}
		values[key] = value
		// Remember each successful extraction even if a later extraction fails
		// or another step overwrites this auth key.
		rememberSession(ctx, map[string]any{key: value})
	}
	maps.Copy(auth, values)
	return nil
}

// Authentication responses can contain credentials before extract has named
// them. CEL diagnostics may echo dynamic keys, so expose only the error class.
func loginResponseError(err error) error {
	code := "SF_EXPR_EVAL"
	var safe *Error
	if errors.As(err, &safe) && safe.Code == "SF_EXPR_LIMIT" || strings.HasPrefix(err.Error(), "SF_EXPR_LIMIT:") {
		code = "SF_EXPR_LIMIT"
	}
	return failure(code, "authentication response expression failed", nil)
}

func (e *Executor) applySession(ctx context.Context, a pkgspec.SessionAuth, current *session, w *wireRequest, vars map[string]any) error {
	vars["auth"] = current.values
	if err := e.headers(ctx, expr.Request, a.Apply.Headers, vars, w.headers); err != nil {
		return err
	}
	for name, value := range a.Apply.Cookies {
		text, err := e.text(ctx, expr.Request, value, vars, false)
		if err != nil {
			return err
		}
		cookie := &http.Cookie{Name: name, Value: text}
		if err := cookie.Valid(); err != nil {
			return failure("SF_UPSTREAM_PROTOCOL", "invalid session cookie", nil)
		}
		request := &http.Request{Header: http.Header{}}
		request.AddCookie(cookie)
		value := w.headers.Get("Cookie") + "; " + request.Header.Get("Cookie")
		if err := setRequestHeader(w.headers, "Cookie", value); err != nil {
			return err
		}
	}
	if a.Apply.Sign != nil {
		return e.sign(ctx, *a.Apply.Sign, w, vars)
	}
	return nil
}
