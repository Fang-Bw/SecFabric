// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteBindingLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteBindingLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteBindingLogic {
	return &DeleteBindingLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteBindingLogic) DeleteBinding(req *types.IDRequest) (resp *types.Success, err error) {
	return success(l.svcCtx.Admin.DeleteBinding(l.ctx, req.ID))
}
