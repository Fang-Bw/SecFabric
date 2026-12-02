// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PreviewDispatchLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPreviewDispatchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PreviewDispatchLogic {
	return &PreviewDispatchLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PreviewDispatchLogic) PreviewDispatch(req *types.DispatchPreviewRequest) (resp *types.DispatchResponse, err error) {
	return convert[types.DispatchResponse](l.svcCtx.Dispatch.Preview(l.ctx, dispatchRequest(&types.DispatchRequest{Kind: req.Kind, Event: req.Event, Reason: req.Reason, IdempotencyKey: req.IdempotencyKey})))
}
