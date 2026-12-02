// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CapabilitiesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCapabilitiesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CapabilitiesLogic {
	return &CapabilitiesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CapabilitiesLogic) Capabilities() (resp *types.CapabilitiesResponse, err error) {
	return convert[types.CapabilitiesResponse](items(l.svcCtx.Query.Capabilities(l.ctx)))
}
