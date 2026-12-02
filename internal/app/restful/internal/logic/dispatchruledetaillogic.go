// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DispatchRuleDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDispatchRuleDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DispatchRuleDetailLogic {
	return &DispatchRuleDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DispatchRuleDetailLogic) DispatchRuleDetail(req *types.IDRequest) (resp *types.DispatchRule, err error) {
	return convert[types.DispatchRule](l.svcCtx.Dispatch.GetRule(l.ctx, req.ID))
}
