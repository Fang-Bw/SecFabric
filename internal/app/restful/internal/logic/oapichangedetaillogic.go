// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type OAPIChangeDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOAPIChangeDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OAPIChangeDetailLogic {
	return &OAPIChangeDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OAPIChangeDetailLogic) OAPIChangeDetail(req *types.OAPIIDRequest) (resp *types.OAPIChangeDetail, err error) {
	return convert[types.OAPIChangeDetail](l.svcCtx.Changes.Get(l.ctx, req.ID))
}
