// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DataSourcesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDataSourcesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DataSourcesLogic {
	return &DataSourcesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DataSourcesLogic) DataSources(req *types.DataSourcesFilter) (resp *types.DataSourcesResponse, err error) {
	return convert[types.DataSourcesResponse](l.svcCtx.DataQuery.Sources(l.ctx, req.Kind, req.DataType))
}
