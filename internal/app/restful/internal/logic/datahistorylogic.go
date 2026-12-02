// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DataHistoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDataHistoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DataHistoryLogic {
	return &DataHistoryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DataHistoryLogic) DataHistory() (resp *types.DataHistoryResponse, err error) {
	items, err := l.svcCtx.DataQuery.History(l.ctx)
	if err != nil {
		return nil, err
	}
	return convert[types.DataHistoryResponse](map[string]any{"items": items}, nil)
}
