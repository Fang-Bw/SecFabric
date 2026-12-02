// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PackageStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPackageStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PackageStatusLogic {
	return &PackageStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PackageStatusLogic) PackageStatus(req *types.PackageStatusRequest) (resp *types.PackageSummary, err error) {
	return convert[types.PackageSummary](l.svcCtx.Registry.SetStatus(l.ctx, req.ID, req.Status))
}
