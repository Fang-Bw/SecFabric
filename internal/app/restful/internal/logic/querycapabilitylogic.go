// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"github.com/JimWen/secfabric/internal/query"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryCapabilityLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryCapabilityLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryCapabilityLogic {
	return &QueryCapabilityLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryCapabilityLogic) QueryCapability(req *types.CapabilityQueryRequest) (resp *types.CapabilityQueryResponse, err error) {
	return convert[types.CapabilityQueryResponse](l.svcCtx.Query.Execute(l.ctx, query.Request{Capability: req.Capability, Selector: query.Selector{Labels: req.Selector.Labels, DeviceIDs: req.Selector.DeviceIds, DeviceTypes: req.Selector.DeviceTypes}, Input: req.Input, Limit: req.Limit, Timeout: req.Timeout, DeviceTimeout: req.DeviceTimeout}))
}
