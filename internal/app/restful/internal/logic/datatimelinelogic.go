// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DataTimelineLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDataTimelineLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DataTimelineLogic {
	return &DataTimelineLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DataTimelineLogic) DataTimeline(req *types.DataTimelineRequest) (resp *types.DataTimelineResponse, err error) {
	return convert[types.DataTimelineResponse](l.svcCtx.DataQuery.Timeline(l.ctx, req.ID, req.Span))
}
