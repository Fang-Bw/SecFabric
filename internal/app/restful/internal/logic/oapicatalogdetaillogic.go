// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type OAPICatalogDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOAPICatalogDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OAPICatalogDetailLogic {
	return &OAPICatalogDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OAPICatalogDetailLogic) OAPICatalogDetail(req *types.CatalogIDRequest) (resp *types.CatalogEntry, err error) {
	return convert[types.CatalogEntry](l.svcCtx.Catalog.Get(l.ctx, req.ID))
}
