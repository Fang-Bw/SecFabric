// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CatalogInstallLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCatalogInstallLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CatalogInstallLogic {
	return &CatalogInstallLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CatalogInstallLogic) CatalogInstall(req *types.CatalogIDRequest) (resp *types.CatalogInstallResponse, err error) {
	return convert[types.CatalogInstallResponse](l.svcCtx.Catalog.Install(l.ctx, req.ID))
}
