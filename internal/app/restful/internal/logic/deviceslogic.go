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

type DevicesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDevicesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DevicesLogic {
	return &DevicesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DevicesLogic) Devices(req *types.DeviceFilter) (resp *types.DevicesResponse, err error) {
	labels, err := deviceLabels(req.Labels)
	if err != nil {
		return nil, err
	}
	return convert[types.DevicesResponse](l.svcCtx.Devices.List(l.ctx, device.Filter{Page: req.Page, PageSize: req.PageSize, Keyword: req.Keyword, PackageName: req.PackageName, HealthStatus: req.HealthStatus, Labels: labels}))
}
