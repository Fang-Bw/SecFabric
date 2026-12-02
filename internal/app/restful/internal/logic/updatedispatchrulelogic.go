// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateDispatchRuleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateDispatchRuleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateDispatchRuleLogic {
	return &UpdateDispatchRuleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateDispatchRuleLogic) UpdateDispatchRule(req *types.UpdateDispatchRuleRequest) (resp *types.DispatchRule, err error) {
	rule, err := dispatchRule(&req.DispatchRuleInput)
	if err != nil {
		return nil, err
	}
	return convert[types.DispatchRule](l.svcCtx.Dispatch.SaveRule(l.ctx, req.ID, rule))
}
