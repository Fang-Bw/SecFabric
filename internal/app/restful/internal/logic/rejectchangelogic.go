// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RejectChangeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRejectChangeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RejectChangeLogic {
	return &RejectChangeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RejectChangeLogic) RejectChange(req *types.DecisionRequest) (resp *types.ChangeDetail, err error) {
	return convert[types.ChangeDetail](l.svcCtx.Changes.Decide(l.ctx, req.ID, "reject", req.Comment))
}
