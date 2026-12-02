// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type WebhookDeliveriesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewWebhookDeliveriesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WebhookDeliveriesLogic {
	return &WebhookDeliveriesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *WebhookDeliveriesLogic) WebhookDeliveries(req *types.IDRequest) (resp *types.DeliveriesResponse, err error) {
	value, e := l.svcCtx.Notifications.Deliveries(l.ctx, req.ID)
	out, err := items(value, e)
	return convert[types.DeliveriesResponse](out, err)
}
