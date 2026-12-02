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

type ProbeDeviceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewProbeDeviceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProbeDeviceLogic {
	return &ProbeDeviceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ProbeDeviceLogic) ProbeDevice(req *types.IDRequest) (resp *types.ProbeResponse, err error) {
	return convert[types.ProbeResponse](l.svcCtx.Devices.Probe(l.ctx, device.ProbeInput{DeviceID: req.ID}))
}
