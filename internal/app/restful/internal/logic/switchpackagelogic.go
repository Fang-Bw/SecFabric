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

type SwitchPackageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSwitchPackageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SwitchPackageLogic {
	return &SwitchPackageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SwitchPackageLogic) SwitchPackage(req *types.SwitchPackageRequest) (resp *types.SwitchPackageResponse, err error) {
	return convert[types.SwitchPackageResponse](l.svcCtx.Devices.Switch(l.ctx, req.ID, device.SwitchInput{PackageName: req.PackageName, PackageVersion: req.PackageVersion, DryRun: req.DryRun}))
}
