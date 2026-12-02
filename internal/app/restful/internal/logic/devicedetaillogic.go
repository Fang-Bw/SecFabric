// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeviceDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeviceDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeviceDetailLogic {
	return &DeviceDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeviceDetailLogic) DeviceDetail(req *types.IDRequest) (resp *types.Device, err error) {
	return convert[types.Device](l.svcCtx.Devices.Get(l.ctx, req.ID))
}
