// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DataSearchLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDataSearchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DataSearchLogic {
	return &DataSearchLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DataSearchLogic) DataSearch(req *types.DataSearchRequest) (resp *types.DataSearchResponse, err error) {
	request, err := dataRequest(req)
	if err != nil {
		return nil, err
	}
	return convert[types.DataSearchResponse](l.svcCtx.DataQuery.Search(l.ctx, request))
}
