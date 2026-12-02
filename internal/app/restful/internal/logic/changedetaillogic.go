// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ChangeDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewChangeDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChangeDetailLogic {
	return &ChangeDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ChangeDetailLogic) ChangeDetail(req *types.IDRequest) (resp *types.ChangeDetail, err error) {
	return convert[types.ChangeDetail](l.svcCtx.Changes.Get(l.ctx, req.ID))
}
