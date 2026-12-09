// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"
	"github.com/JimWen/secfabric/internal/device"

	"github.com/zeromicro/go-zero/core/logx"
)

type OAPIDeviceOperationsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOAPIDeviceOperationsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OAPIDeviceOperationsLogic {
	return &OAPIDeviceOperationsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OAPIDeviceOperationsLogic) OAPIDeviceOperations(req *types.OAPIOperationsFilter) (resp *types.OAPIDeviceOperationsResponse, err error) {
	return convert[types.OAPIDeviceOperationsResponse](l.svcCtx.Devices.ReadonlyOperations(l.ctx, req.ID, device.OperationsFilter{
		Class:         req.Class,
		Tag:           req.Tag,
		Keyword:       req.Keyword,
		Op:            req.Op,
		IncludeSchema: req.IncludeSchema,
	}))
}
