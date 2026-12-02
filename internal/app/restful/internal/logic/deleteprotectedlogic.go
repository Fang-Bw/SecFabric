// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteProtectedLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteProtectedLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteProtectedLogic {
	return &DeleteProtectedLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteProtectedLogic) DeleteProtected(req *types.IDRequest) (resp *types.Success, err error) {
	return success(l.svcCtx.Changes.DeleteProtected(l.ctx, req.ID))
}
