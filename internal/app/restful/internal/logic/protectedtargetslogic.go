// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ProtectedTargetsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewProtectedTargetsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProtectedTargetsLogic {
	return &ProtectedTargetsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ProtectedTargetsLogic) ProtectedTargets() (resp *types.ProtectedResponse, err error) {
	value, e := l.svcCtx.Changes.Protected(l.ctx)
	out, err := items(value, e)
	return convert[types.ProtectedResponse](out, err)
}
