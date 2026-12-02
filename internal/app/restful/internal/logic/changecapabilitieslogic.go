// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ChangeCapabilitiesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewChangeCapabilitiesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChangeCapabilitiesLogic {
	return &ChangeCapabilitiesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ChangeCapabilitiesLogic) ChangeCapabilities() (resp *types.CapabilitiesResponse, err error) {
	value, e := l.svcCtx.Changes.Capabilities(l.ctx)
	out, err := items(value, e)
	return convert[types.CapabilitiesResponse](out, err)
}
