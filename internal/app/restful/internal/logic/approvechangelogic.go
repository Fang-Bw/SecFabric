// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ApproveChangeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewApproveChangeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApproveChangeLogic {
	return &ApproveChangeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ApproveChangeLogic) ApproveChange(req *types.DecisionRequest) (resp *types.ChangeDetail, err error) {
	return convert[types.ChangeDetail](l.svcCtx.Changes.Decide(l.ctx, req.ID, "approve", req.Comment))
}
