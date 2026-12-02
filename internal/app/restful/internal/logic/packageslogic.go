// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"github.com/JimWen/secfabric/internal/registry"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PackagesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPackagesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PackagesLogic {
	return &PackagesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PackagesLogic) Packages(req *types.PackageFilter) (resp *types.PackagesResponse, err error) {
	return convert[types.PackagesResponse](l.svcCtx.Registry.List(l.ctx, registry.Filter{Page: req.Page, PageSize: req.PageSize, Keyword: req.Keyword, Vendor: req.Vendor, DeviceType: req.DeviceType, Status: req.Status}))
}
