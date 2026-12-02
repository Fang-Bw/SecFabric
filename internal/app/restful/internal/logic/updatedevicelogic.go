// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"github.com/JimWen/secfabric/internal/device"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateDeviceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateDeviceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateDeviceLogic {
	return &UpdateDeviceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateDeviceLogic) UpdateDevice(req *types.UpdateDeviceRequest) (resp *types.Device, err error) {
	return convert[types.Device](l.svcCtx.Devices.Update(l.ctx, req.ID, device.WriteInput{Name: req.Name, Labels: req.Labels, Config: req.Config, Secrets: req.Secrets, Enabled: req.Enabled}))
}
