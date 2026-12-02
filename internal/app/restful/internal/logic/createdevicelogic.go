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

type CreateDeviceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateDeviceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateDeviceLogic {
	return &CreateDeviceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateDeviceLogic) CreateDevice(req *types.CreateDeviceRequest) (resp *types.Device, err error) {
	return convert[types.Device](l.svcCtx.Devices.Create(l.ctx, device.WriteInput{Name: req.Name, PackageName: req.PackageName, PackageVersion: req.PackageVersion, Labels: req.Labels, Config: req.Config, Secrets: req.Secrets, Enabled: req.Enabled}))
}
