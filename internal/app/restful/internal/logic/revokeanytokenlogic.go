// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RevokeAnyTokenLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRevokeAnyTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RevokeAnyTokenLogic {
	return &RevokeAnyTokenLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RevokeAnyTokenLogic) RevokeAnyToken(req *types.IDRequest) (resp *types.Success, err error) {
	return success(l.svcCtx.Auth.RevokeToken(l.ctx, req.ID, true))
}
