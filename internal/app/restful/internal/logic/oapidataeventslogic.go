// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type OAPIDataEventsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOAPIDataEventsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OAPIDataEventsLogic {
	return &OAPIDataEventsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OAPIDataEventsLogic) OAPIDataEvents(req *types.DataSessionRequest) (resp *types.DataEventsResponse, err error) {
	sort, err := dataSort(req.Sort)
	if err != nil {
		return nil, err
	}
	return convert[types.DataEventsResponse](l.svcCtx.DataQuery.Events(l.ctx, req.ID, req.Page, req.PageSize, sort))
}
