// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"github.com/JimWen/secfabric/internal/catalog"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CatalogListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCatalogListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CatalogListLogic {
	return &CatalogListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CatalogListLogic) CatalogList(req *types.CatalogFilter) (resp *types.CatalogResponse, err error) {
	return convert[types.CatalogResponse](l.svcCtx.Catalog.List(l.ctx, catalog.Filter{Group: req.Group, Page: req.Page, PageSize: req.PageSize, Category: req.Category, Vendor: req.Vendor, ProductVersion: req.ProductVersion, Tier: req.Tier, Verification: req.Verification, HasDatasets: req.HasDatasets, Keyword: req.Keyword}))
}
