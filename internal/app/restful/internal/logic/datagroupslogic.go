// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"strings"

	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DataGroupsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDataGroupsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DataGroupsLogic {
	return &DataGroupsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DataGroupsLogic) DataGroups(req *types.DataGroupsRequest) (resp *types.DataDistributionResponse, err error) {
	return convert[types.DataDistributionResponse](l.svcCtx.DataQuery.Groups(l.ctx, req.ID, strings.Split(req.By, ","), req.Limit))
}
