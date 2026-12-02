// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type TestWebhookLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTestWebhookLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TestWebhookLogic {
	return &TestWebhookLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TestWebhookLogic) TestWebhook(req *types.IDRequest) (resp *types.Success, err error) {
	return success(l.svcCtx.Notifications.Test(l.ctx, req.ID))
}
