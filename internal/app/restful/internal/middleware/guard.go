package middleware

import (
	"context"
	"mime"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/app/restful/internal/httpio"
	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/google/uuid"
)

type Guard struct {
	auth                                            *auth.Service
	login, loginPair, changeIP, changeAccount, oapi *limiter
	clientIPs                                       *auth.ClientIPResolver
}

func New(service *auth.Service) *Guard {
	guard, _ := NewConfigured(service, nil, 600)
	return guard
}

// NewConfigured applies validated ingress settings; rate buckets are shared across
// all routes on this server and never include raw credentials.
func NewConfigured(service *auth.Service, trustedProxies []string, oapiRatePerMinute int) (*Guard, error) {
	clientIPs, err := auth.NewClientIPResolver(trustedProxies)
	if err != nil {
		return nil, err
	}
	if oapiRatePerMinute < 1 || oapiRatePerMinute > 1000000 {
		return nil, auth.Invalid("Security.OAPIRatePerMinute must be between 1 and 1000000")
	}
	return &Guard{
		auth: service, clientIPs: clientIPs,
		login:         newLimiter(4096, 10, time.Minute, time.Now),
		loginPair:     newLimiter(4096, 5, time.Minute, time.Now),
		changeIP:      newLimiter(4096, 5, time.Minute, time.Now),
		changeAccount: newLimiter(4096, 5, time.Minute, time.Now),
		oapi:          newLimiter(4096, oapiRatePerMinute, time.Minute, time.Now),
	}, nil
}

var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func Base(next http.Handler) http.Handler { return base(next, nil) }

func (g *Guard) Base(next http.Handler) http.Handler { return base(next, g.clientIPs) }

func base(next http.Handler, clientIPs *auth.ClientIPResolver) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if !requestIDPattern.MatchString(id) {
			id = uuid.NewString()
		}
		w.Header().Set("X-Request-ID", id)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		w.Header().Set("Cache-Control", "no-store")
		agent := r.UserAgent()
		if len(agent) > 512 {
			agent = agent[:512]
		}
		r = r.WithContext(auth.WithRequestInfo(r.Context(), auth.RequestInfo{IP: clientIPs.IP(r), UserAgent: agent, RequestID: id}))
		limit := httpio.MaxBodyBytes
		if r.Method == "POST" && r.URL.Path == "/api/v1/packages/import" {
			limit = 20 << 20
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		route := &routeInfo{method: r.Method, path: "unmatched"}
		r = r.WithContext(context.WithValue(r.Context(), routeKey{}, route))
		writer := &responseState{ResponseWriter: w}
		defer recoverRequest(r.Context(), writer, route, id)
		next.ServeHTTP(writer, r)
	})
}
func clientIP(r *http.Request) string { return (*auth.ClientIPResolver)(nil).IP(r) }

func (g *Guard) ForRoute(method, path string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if route, ok := r.Context().Value(routeKey{}).(*routeInfo); ok {
			route.method, route.path = method, path
		}
		ctx, err := g.authorize(r, method, path)
		if err != nil {
			if e, ok := err.(*rateLimitError); ok {
				w.Header().Set("Retry-After", strconv.FormatInt(max(1, int64((e.wait+time.Second-1)/time.Second)), 10))
			}
			httpio.Error(r.Context(), w, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
func (g *Guard) authorize(r *http.Request, method, path string) (context.Context, error) {
	ctx := r.Context()
	policy, ok := rbac.RoutePolicyFor(method, path)
	if !ok {
		return ctx, auth.Forbidden()
	}
	if policy.Public {
		return ctx, g.publicRequest(r, path)
	}
	principal, err := g.authenticate(r, path)
	if err != nil {
		return ctx, err
	}
	ctx = rbac.WithPrincipal(ctx, principal)
	if isOAPI(path) {
		if wait := g.oapi.take(strconv.FormatInt(principal.TokenID, 10)); wait > 0 {
			return ctx, limited(wait)
		}
	}
	if principal.MustChangePassword && !policy.AllowPasswordChange {
		return ctx, httpio.StatusError(403, "SF_PASSWORD_CHANGE_REQUIRED", "Password change required")
	}
	if policy.Permission != "" && !principal.Permissions.Has(policy.Permission) {
		return ctx, auth.Forbidden()
	}
	if principal.Kind == rbac.KindSession && isWrite(method) {
		if path == "/api/v1/packages/import" {
			if r.Header.Get("X-SF-CSRF") != "1" {
				return ctx, httpio.StatusError(403, "SF_CSRF_REQUIRED", "Package upload requires X-SF-CSRF: 1")
			}
		} else if err := requireJSON(r); err != nil {
			return ctx, err
		}
	}
	if path == "/api/v1/auth/change-password" {
		if wait := g.changeIP.take(g.clientIPs.IP(r)); wait > 0 {
			return ctx, limited(wait)
		}
		if wait := g.changeAccount.take(strconv.FormatInt(principal.UserID, 10)); wait > 0 {
			return ctx, limited(wait)
		}
	}
	return ctx, nil
}
func (g *Guard) publicRequest(r *http.Request, path string) error {
	if path != "/api/v1/auth/login" {
		return nil
	}
	if err := requireJSON(r); err != nil {
		return err
	}
	if wait := g.login.take(g.clientIPs.IP(r)); wait > 0 {
		return limited(wait)
	}
	return g.limitLoginPair(r)
}
func (g *Guard) authenticate(r *http.Request, routePath string) (*rbac.Principal, error) {
	values, exists := r.Header["Authorization"]
	if exists {
		if len(values) != 1 {
			return nil, auth.Unauthenticated()
		}
		parts := strings.Fields(values[0])
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return nil, auth.Unauthenticated()
		}
		return g.auth.AuthenticateToken(r.Context(), parts[1])
	}
	// Authentication follows the registered route, exactly as authorization does.
	// The router may normalize repeated slashes or dot segments in the raw URL.
	if isOAPI(routePath) {
		return nil, auth.Unauthenticated()
	}
	cookie, err := r.Cookie("sf_session")
	if err != nil {
		return nil, auth.Unauthenticated()
	}
	return g.auth.AuthenticateSession(r.Context(), cookie.Value)
}
func isOAPI(path string) bool { return path == "/oapi/v1" || strings.HasPrefix(path, "/oapi/v1/") }

func requireJSON(r *http.Request) error {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		return httpio.StatusError(415, "SF_UNSUPPORTED_MEDIA_TYPE", "Content-Type must be application/json")
	}
	return nil
}
func isWrite(method string) bool {
	return method == "POST" || method == "PATCH" || method == "PUT" || method == "DELETE"
}

type rateLimitError struct {
	error
	wait time.Duration
}

func (e *rateLimitError) Unwrap() error { return e.error }
func limited(wait time.Duration) error {
	return &rateLimitError{httpio.StatusError(429, "SF_RATE_LIMITED", "Too many requests; try again later"), wait}
}
