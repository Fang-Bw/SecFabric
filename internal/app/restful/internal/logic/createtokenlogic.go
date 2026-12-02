// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"github.com/JimWen/secfabric/internal/app/restful/internal/httpio"
	"github.com/JimWen/secfabric/internal/auth"
	"time"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateTokenLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateTokenLogic {
	return &CreateTokenLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateTokenLogic) CreateToken(req *types.CreateTokenRequest) (resp *types.CreatedToken, err error) {
	var expiry *time.Time
	if req.ExpiresAt != nil {
		expiry, err = timestamp(*req.ExpiresAt)
		if err != nil {
			return nil, err
		}
		if expiry == nil {
			return nil, auth.Invalid("expiresAt must be RFC3339 or null")
		}
	}
	return convert[types.CreatedToken](l.svcCtx.Auth.CreateToken(l.ctx, auth.CreateTokenInput{Name: req.Name, Scopes: req.Scopes, Selector: httpio.RawField(l.ctx, "selector"), ExpiresAt: expiry}))
}
