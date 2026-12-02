package auth

import (
	"context"

	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

type workflowUserKey struct{}

// WithWorkflowUser selects the initiating user of a persisted internal workflow.
// It grants no permissions: every WithActor call reloads the active user, current
// role bindings and scope inside the identity transaction. HTTP credentials never
// create this private context marker, and a bare KindUser principal is rejected.
func WithWorkflowUser(ctx context.Context, userID int64) context.Context {
	ctx = context.WithValue(ctx, workflowUserKey{}, userID)
	return rbac.WithPrincipal(ctx, &rbac.Principal{Kind: rbac.KindUser, UserID: userID})
}

func (s *Service) resolveContextActor(ctx context.Context, tx *gorm.DB, actor *rbac.Principal) (*rbac.Principal, error) {
	if actor.Kind != rbac.KindUser {
		return s.resolveActor(tx, actor)
	}
	id, ok := ctx.Value(workflowUserKey{}).(int64)
	if !ok || id <= 0 || id != actor.UserID {
		return nil, Unauthenticated()
	}
	p, err := s.resolveUser(tx, id)
	if err == nil {
		p.Kind = rbac.KindUser
	}
	return p, err
}
