// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DataParseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDataParseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DataParseLogic {
	return &DataParseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DataParseLogic) DataParse(req *types.DataParseRequest) (resp *types.DataParseResponse, err error) {
	n, err := dataFilter(req.Filter)
	if err != nil {
		return nil, err
	}
	return convert[types.DataParseResponse](l.svcCtx.DataQuery.Parse(l.ctx, req.Kind, req.Q, n))
}
