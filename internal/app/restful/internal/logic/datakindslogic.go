// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DataKindsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDataKindsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DataKindsLogic {
	return &DataKindsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DataKindsLogic) DataKinds() (resp *types.DataKindsResponse, err error) {
	items, err := l.svcCtx.DataQuery.Kinds(l.ctx)
	if err != nil {
		return nil, err
	}
	return convert[types.DataKindsResponse](map[string]any{"items": items, "total": len(items)}, nil)
}
