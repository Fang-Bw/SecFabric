// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type BindingUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBindingUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BindingUserLogic {
	return &BindingUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *BindingUserLogic) BindingUser(req *types.BindingUserRequest) (resp *types.BindingUser, err error) {
	return convert[types.BindingUser](l.svcCtx.Admin.BindingUser(l.ctx, req.Username))
}
