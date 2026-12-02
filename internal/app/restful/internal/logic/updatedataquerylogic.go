// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateDataQueryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateDataQueryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateDataQueryLogic {
	return &UpdateDataQueryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateDataQueryLogic) UpdateDataQuery(req *types.UpdateDataQueryRequest) (resp *types.DataSavedQuery, err error) {
	r, err := dataRequest(req.Spec)
	if err != nil {
		return nil, err
	}
	return convert[types.DataSavedQuery](l.svcCtx.DataQuery.Save(l.ctx, req.ID, req.Name, req.Shared, r))
}
