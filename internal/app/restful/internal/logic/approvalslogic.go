// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ApprovalsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewApprovalsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApprovalsLogic {
	return &ApprovalsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ApprovalsLogic) Approvals(req *types.ApprovalFilter) (resp *types.ApprovalResponse, err error) {
	value, e := l.svcCtx.Changes.Approvals(l.ctx, req.Status)
	out, err := items(value, e)
	return convert[types.ApprovalResponse](out, err)
}
