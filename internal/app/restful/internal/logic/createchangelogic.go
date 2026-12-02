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

type CreateChangeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateChangeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateChangeLogic {
	return &CreateChangeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateChangeLogic) CreateChange(req *types.ChangeRequest) (resp *types.ChangeDetail, err error) {
	return convert[types.ChangeDetail](l.svcCtx.Changes.Create(l.ctx, change.Request{Capability: req.Capability, Selector: query.Selector{Labels: req.Selector.Labels, DeviceIDs: req.Selector.DeviceIds, DeviceTypes: req.Selector.DeviceTypes}, Input: req.Input, Reason: req.Reason, TTL: req.TTL, IdempotencyKey: req.IdempotencyKey, AllowInternal: req.AllowInternal, DryRun: req.DryRun}))
}
