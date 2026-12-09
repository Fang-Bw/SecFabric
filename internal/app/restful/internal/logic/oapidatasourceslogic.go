// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type OAPIDataSourcesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOAPIDataSourcesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OAPIDataSourcesLogic {
	return &OAPIDataSourcesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OAPIDataSourcesLogic) OAPIDataSources(req *types.OAPIDataSourcesFilter) (resp *types.OAPIDataSourcesResponse, err error) {
	return convert[types.OAPIDataSourcesResponse](l.svcCtx.DataQuery.Sources(l.ctx, req.Kind, req.DataType))
}
