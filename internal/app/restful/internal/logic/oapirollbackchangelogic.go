// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type OAPIRollbackChangeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOAPIRollbackChangeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OAPIRollbackChangeLogic {
	return &OAPIRollbackChangeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OAPIRollbackChangeLogic) OAPIRollbackChange(req *types.OAPIRollbackRequest) (resp *types.OAPIChangeDetail, err error) {
	return convert[types.OAPIChangeDetail](l.svcCtx.Changes.Rollback(l.ctx, req.ID, req.Reason, false))
}
