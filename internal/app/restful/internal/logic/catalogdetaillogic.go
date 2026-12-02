// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CatalogDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCatalogDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CatalogDetailLogic {
	return &CatalogDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CatalogDetailLogic) CatalogDetail(req *types.CatalogIDRequest) (resp *types.CatalogEntry, err error) {
	return convert[types.CatalogEntry](l.svcCtx.Catalog.Get(l.ctx, req.ID))
}
