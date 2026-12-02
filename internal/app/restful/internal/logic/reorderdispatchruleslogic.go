// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ReorderDispatchRulesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewReorderDispatchRulesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReorderDispatchRulesLogic {
	return &ReorderDispatchRulesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ReorderDispatchRulesLogic) ReorderDispatchRules(req *types.DispatchOrderRequest) (resp *types.Success, err error) {
	return success(l.svcCtx.Dispatch.Reorder(l.ctx, req.IDs))
}
