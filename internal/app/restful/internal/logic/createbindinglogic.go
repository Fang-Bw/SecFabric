// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"github.com/JimWen/secfabric/internal/app/restful/internal/httpio"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateBindingLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateBindingLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateBindingLogic {
	return &CreateBindingLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateBindingLogic) CreateBinding(req *types.CreateBindingRequest) (resp *types.Binding, err error) {
	return convert[types.Binding](l.svcCtx.Admin.CreateBinding(l.ctx, req.UserID, req.RoleID, httpio.RawField(l.ctx, "scope")))
}
