// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DispatchTargetsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDispatchTargetsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DispatchTargetsLogic {
	return &DispatchTargetsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DispatchTargetsLogic) DispatchTargets(req *types.ListRequest) (resp *types.DispatchTargetsResponse, err error) {
	return convert[types.DispatchTargetsResponse](l.svcCtx.Dispatch.ListTargets(l.ctx, req.Page, req.PageSize))
}
