// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DataSavedQueriesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDataSavedQueriesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DataSavedQueriesLogic {
	return &DataSavedQueriesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DataSavedQueriesLogic) DataSavedQueries() (resp *types.DataSavedQueriesResponse, err error) {
	items, err := l.svcCtx.DataQuery.Saved(l.ctx)
	if err != nil {
		return nil, err
	}
	return convert[types.DataSavedQueriesResponse](map[string]any{"items": items}, nil)
}
