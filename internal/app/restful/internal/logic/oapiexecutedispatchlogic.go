// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type OAPIExecuteDispatchLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOAPIExecuteDispatchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OAPIExecuteDispatchLogic {
	return &OAPIExecuteDispatchLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OAPIExecuteDispatchLogic) OAPIExecuteDispatch(req *types.OAPIDispatchRequest) (resp *types.DispatchResponse, err error) {
	if req.HeaderIdempotencyKey != "" {
		req.IdempotencyKey = req.HeaderIdempotencyKey
	}
	return convert[types.DispatchResponse](l.svcCtx.Dispatch.Execute(l.ctx, dispatchRequest(&req.DispatchRequest)))
}
