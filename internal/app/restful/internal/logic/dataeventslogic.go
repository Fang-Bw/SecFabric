// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DataEventsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDataEventsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DataEventsLogic {
	return &DataEventsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DataEventsLogic) DataEvents(req *types.DataSessionRequest) (resp *types.DataEventsResponse, err error) {
	sort, err := dataSort(req.Sort)
	if err != nil {
		return nil, err
	}
	return convert[types.DataEventsResponse](l.svcCtx.DataQuery.Events(l.ctx, req.ID, req.Page, req.PageSize, sort))
}
