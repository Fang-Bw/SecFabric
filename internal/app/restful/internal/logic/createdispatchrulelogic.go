// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateDispatchRuleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateDispatchRuleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateDispatchRuleLogic {
	return &CreateDispatchRuleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateDispatchRuleLogic) CreateDispatchRule(req *types.DispatchRuleInput) (resp *types.DispatchRule, err error) {
	rule, err := dispatchRule(req)
	if err != nil {
		return nil, err
	}
	return convert[types.DispatchRule](l.svcCtx.Dispatch.SaveRule(l.ctx, 0, rule))
}
