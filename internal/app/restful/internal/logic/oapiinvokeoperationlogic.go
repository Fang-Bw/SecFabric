// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type OAPIInvokeOperationLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOAPIInvokeOperationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OAPIInvokeOperationLogic {
	return &OAPIInvokeOperationLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OAPIInvokeOperationLogic) OAPIInvokeOperation(req *types.OAPIInvokeRequest) (resp *types.OAPIOperationResult, err error) {
	return convert[types.OAPIOperationResult](l.svcCtx.Devices.Invoke(l.ctx, req.ID, req.Operation, req.Input))
}
