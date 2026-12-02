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

type CreateWebhookLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateWebhookLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateWebhookLogic {
	return &CreateWebhookLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateWebhookLogic) CreateWebhook(req *types.WebhookInput) (resp *types.Webhook, err error) {
	return convert[types.Webhook](l.svcCtx.Notifications.Save(l.ctx, 0, notification.Input{Name: req.Name, URL: req.URL, Events: req.Events, Secret: req.Secret, Enabled: req.Enabled}))
}
