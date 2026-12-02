// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type VerifyAuditLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewVerifyAuditLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VerifyAuditLogic {
	return &VerifyAuditLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *VerifyAuditLogic) VerifyAudit() (resp *types.VerifyResponse, err error) {
	return convert[types.VerifyResponse](l.svcCtx.Admin.VerifyAudit(l.ctx))
}
