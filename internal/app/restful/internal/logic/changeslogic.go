// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"github.com/JimWen/secfabric/internal/change"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ChangesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewChangesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChangesLogic {
	return &ChangesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ChangesLogic) Changes(req *types.ChangeFilter) (resp *types.ChangesResponse, err error) {
	return convert[types.ChangesResponse](l.svcCtx.Changes.List(l.ctx, change.Filter{Page: req.Page, PageSize: req.PageSize, Status: req.Status, Risk: req.Risk, Capability: req.Capability, Requester: req.Requester, Drift: req.Drift}))
}
