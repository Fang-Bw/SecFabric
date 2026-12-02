package rbac

import "context"

const (
	KindSession = "session"
	KindToken   = "token"
	// KindUser is an internal workflow identity, never a login credential.
	KindUser = "user"
)

// Principal is rebuilt from current user/role state for each authenticated request.
type Principal struct {
	UserID             int64
	Username           string
	Kind               string
	Permissions        PermissionSet
	Scope              Scope
	PermissionScopes   map[string]Scope
	MustChangePassword bool
	SessionID          int64
	TokenID            int64
}

// ScopeFor returns the data scope granted specifically by bindings that confer
// permission, preventing an unrestricted read binding from widening a scoped
// write or administrative permission.
func (p *Principal) ScopeFor(permission string) Scope {
	if p == nil {
		return Scope{Selectors: []Selector{}}
	}
	if permission == "" || p.PermissionScopes == nil {
		return p.Scope
	}
	if scope, ok := p.PermissionScopes[permission]; ok {
		return scope
	}
	return Scope{Selectors: []Selector{}}
}

// WithScope returns a shallow copy of the principal narrowed to scope.
func (p *Principal) WithScope(scope Scope) *Principal {
	if p == nil {
		return nil
	}
	copy := *p
	copy.Scope = scope
	return &copy
}

type principalContextKey struct{}

func WithPrincipal(ctx context.Context, principal *Principal) context.Context {
	return context.WithValue(ctx, principalContextKey{}, principal)
}

func PrincipalFromContext(ctx context.Context) (*Principal, bool) {
	principal, ok := ctx.Value(principalContextKey{}).(*Principal)
	return principal, ok && principal != nil
}
