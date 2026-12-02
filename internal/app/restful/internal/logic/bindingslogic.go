// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type BindingsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBindingsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BindingsLogic {
	return &BindingsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *BindingsLogic) Bindings(req *types.UserIDRequest) (resp *types.BindingsResponse, err error) {
	return convert[types.BindingsResponse](items(l.svcCtx.Admin.Bindings(l.ctx, req.UserID)))
}
