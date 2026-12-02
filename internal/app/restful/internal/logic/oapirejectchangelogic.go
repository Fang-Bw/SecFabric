// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type OAPIRejectChangeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOAPIRejectChangeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OAPIRejectChangeLogic {
	return &OAPIRejectChangeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OAPIRejectChangeLogic) OAPIRejectChange(req *types.OAPIDecisionRequest) (resp *types.OAPIChangeDetail, err error) {
	return convert[types.OAPIChangeDetail](l.svcCtx.Changes.Decide(l.ctx, req.ID, "reject", req.Comment))
}
