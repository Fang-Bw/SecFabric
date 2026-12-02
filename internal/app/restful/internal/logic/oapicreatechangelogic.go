// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/query"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type OAPICreateChangeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOAPICreateChangeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OAPICreateChangeLogic {
	return &OAPICreateChangeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OAPICreateChangeLogic) OAPICreateChange(req *types.OAPIChangeRequest) (resp *types.OAPIChangeDetail, err error) {
	if req.HeaderIdempotencyKey != "" {
		req.IdempotencyKey = req.HeaderIdempotencyKey
	}
	return convert[types.OAPIChangeDetail](l.svcCtx.Changes.Create(l.ctx, change.Request{Capability: req.Capability, Selector: query.Selector{Labels: req.Selector.Labels, DeviceIDs: req.Selector.DeviceIds, DeviceTypes: req.Selector.DeviceTypes}, Input: req.Input, Reason: req.Reason, TTL: req.TTL, IdempotencyKey: req.IdempotencyKey, AllowInternal: req.AllowInternal, DryRun: req.DryRun}))
}
