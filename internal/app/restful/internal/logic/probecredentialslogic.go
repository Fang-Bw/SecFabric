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

type ProbeCredentialsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewProbeCredentialsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProbeCredentialsLogic {
	return &ProbeCredentialsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ProbeCredentialsLogic) ProbeCredentials(req *types.ProbeRequest) (resp *types.ProbeResponse, err error) {
	return convert[types.ProbeResponse](l.svcCtx.Devices.Probe(l.ctx, device.ProbeInput{PackageName: req.PackageName, PackageVersion: req.PackageVersion, Config: req.Config, Secrets: req.Secrets}))
}
