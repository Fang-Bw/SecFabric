// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DispatchRulesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDispatchRulesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DispatchRulesLogic {
	return &DispatchRulesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DispatchRulesLogic) DispatchRules(req *types.ListRequest) (resp *types.DispatchRulesResponse, err error) {
	return convert[types.DispatchRulesResponse](l.svcCtx.Dispatch.ListRules(l.ctx, req.Page, req.PageSize))
}
