// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"github.com/JimWen/secfabric/internal/admin"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type OAPIAuditLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOAPIAuditLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OAPIAuditLogic {
	return &OAPIAuditLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OAPIAuditLogic) OAPIAudit(req *types.OAPIAuditRequest) (resp *types.OAPIAuditResponse, err error) {
	from, err := timestamp(req.From)
	if err != nil {
		return nil, err
	}
	to, err := timestamp(req.To)
	if err != nil {
		return nil, err
	}
	actor, err := actorID(req.ActorID)
	if err != nil {
		return nil, err
	}
	return convert[types.OAPIAuditResponse](l.svcCtx.Admin.Audit(l.ctx, admin.AuditFilter{ListInput: admin.ListInput{Page: req.Page, PageSize: req.PageSize}, From: from, To: to, ActorID: actor, ActorName: req.ActorName, Action: req.Action, ResourceKind: req.ResourceKind, ResourceID: req.ResourceID}))
}
