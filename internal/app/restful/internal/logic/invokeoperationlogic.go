// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type InvokeOperationLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewInvokeOperationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InvokeOperationLogic {
	return &InvokeOperationLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *InvokeOperationLogic) InvokeOperation(req *types.InvokeRequest) (resp *types.OperationResult, err error) {
	return convert[types.OperationResult](l.svcCtx.Devices.Invoke(l.ctx, req.ID, req.Operation, req.Input))
}
