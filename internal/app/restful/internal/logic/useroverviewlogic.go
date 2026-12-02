// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserOverviewLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserOverviewLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserOverviewLogic {
	return &UserOverviewLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserOverviewLogic) UserOverview(req *types.IDRequest) (resp *types.UserOverview, err error) {
	return convert[types.UserOverview](l.svcCtx.Admin.UserOverview(l.ctx, req.ID))
}
