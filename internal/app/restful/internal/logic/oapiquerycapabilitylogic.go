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

type OAPIQueryCapabilityLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOAPIQueryCapabilityLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OAPIQueryCapabilityLogic {
	return &OAPIQueryCapabilityLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OAPIQueryCapabilityLogic) OAPIQueryCapability(req *types.OAPICapabilityQueryRequest) (resp *types.OAPICapabilityQueryResponse, err error) {
	return convert[types.OAPICapabilityQueryResponse](l.svcCtx.Query.Execute(l.ctx, query.Request{Capability: req.Capability, Selector: query.Selector{Labels: req.Selector.Labels, DeviceIDs: req.Selector.DeviceIds, DeviceTypes: req.Selector.DeviceTypes}, Input: req.Input, Limit: req.Limit, Timeout: req.Timeout, DeviceTimeout: req.DeviceTimeout}))
}
