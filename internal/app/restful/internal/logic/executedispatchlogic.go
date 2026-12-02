// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ExecuteDispatchLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewExecuteDispatchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ExecuteDispatchLogic {
	return &ExecuteDispatchLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ExecuteDispatchLogic) ExecuteDispatch(req *types.DispatchRequest) (resp *types.DispatchResponse, err error) {
	return convert[types.DispatchResponse](l.svcCtx.Dispatch.Execute(l.ctx, dispatchRequest(req)))
}
