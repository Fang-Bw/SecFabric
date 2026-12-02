// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DataTopLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDataTopLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DataTopLogic {
	return &DataTopLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DataTopLogic) DataTop(req *types.DataTopRequest) (resp *types.DataDistributionResponse, err error) {
	return convert[types.DataDistributionResponse](l.svcCtx.DataQuery.Top(l.ctx, req.ID, req.Field, req.Limit))
}
