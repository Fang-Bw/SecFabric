// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type WebhooksLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewWebhooksLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WebhooksLogic {
	return &WebhooksLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *WebhooksLogic) Webhooks() (resp *types.WebhooksResponse, err error) {
	value, e := l.svcCtx.Notifications.List(l.ctx)
	out, err := items(value, e)
	return convert[types.WebhooksResponse](out, err)
}
