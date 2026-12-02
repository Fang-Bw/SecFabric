// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteDataQueryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteDataQueryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteDataQueryLogic {
	return &DeleteDataQueryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteDataQueryLogic) DeleteDataQuery(req *types.IDRequest) (resp *types.Success, err error) {
	if err := l.svcCtx.DataQuery.DeleteSaved(l.ctx, req.ID); err != nil {
		return nil, err
	}
	return &types.Success{Ok: true}, nil
}
