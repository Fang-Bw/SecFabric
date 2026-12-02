// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"github.com/JimWen/secfabric/internal/change"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateProtectedLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateProtectedLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateProtectedLogic {
	return &CreateProtectedLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateProtectedLogic) CreateProtected(req *types.ProtectedInput) (resp *types.ProtectedTarget, err error) {
	return convert[types.ProtectedTarget](l.svcCtx.Changes.SaveProtected(l.ctx, 0, change.ProtectedInput{Kind: req.Kind, Value: req.Value, Reason: req.Reason}))
}
