// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveDataQueryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveDataQueryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveDataQueryLogic {
	return &SaveDataQueryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveDataQueryLogic) SaveDataQuery(req *types.SaveDataQueryRequest) (resp *types.DataSavedQuery, err error) {
	r, err := dataRequest(req.Spec)
	if err != nil {
		return nil, err
	}
	return convert[types.DataSavedQuery](l.svcCtx.DataQuery.Save(l.ctx, 0, req.Name, req.Shared, r))
}
