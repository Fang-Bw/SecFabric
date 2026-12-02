// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"github.com/JimWen/secfabric/internal/notification"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateWebhookLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateWebhookLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateWebhookLogic {
	return &UpdateWebhookLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateWebhookLogic) UpdateWebhook(req *types.WebhookUpdate) (resp *types.Webhook, err error) {
	return convert[types.Webhook](l.svcCtx.Notifications.Save(l.ctx, req.ID, notification.Input{Name: req.Name, URL: req.URL, Events: req.Events, Secret: req.Secret, Enabled: req.Enabled}))
}
