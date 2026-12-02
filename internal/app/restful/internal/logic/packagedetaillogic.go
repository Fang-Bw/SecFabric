// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PackageDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPackageDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PackageDetailLogic {
	return &PackageDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PackageDetailLogic) PackageDetail(req *types.IDRequest) (resp *types.PackageDetail, err error) {
	return convert[types.PackageDetail](l.svcCtx.Registry.Get(l.ctx, req.ID))
}
