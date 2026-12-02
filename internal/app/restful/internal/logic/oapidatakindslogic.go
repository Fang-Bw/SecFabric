// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type OAPIDataKindsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOAPIDataKindsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OAPIDataKindsLogic {
	return &OAPIDataKindsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OAPIDataKindsLogic) OAPIDataKinds() (resp *types.DataKindsResponse, err error) {
	items, err := l.svcCtx.DataQuery.Kinds(l.ctx)
	if err != nil {
		return nil, err
	}
	return convert[types.DataKindsResponse](map[string]any{"items": items, "total": len(items)}, nil)
}
