// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RollbackChangeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRollbackChangeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RollbackChangeLogic {
	return &RollbackChangeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RollbackChangeLogic) RollbackChange(req *types.RollbackRequest) (resp *types.ChangeDetail, err error) {
	return convert[types.ChangeDetail](l.svcCtx.Changes.Rollback(l.ctx, req.ID, req.Reason, false))
}
