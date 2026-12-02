// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteDispatchRuleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteDispatchRuleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteDispatchRuleLogic {
	return &DeleteDispatchRuleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteDispatchRuleLogic) DeleteDispatchRule(req *types.IDRequest) (resp *types.Success, err error) {
	return success(l.svcCtx.Dispatch.DeleteRule(l.ctx, req.ID))
}
