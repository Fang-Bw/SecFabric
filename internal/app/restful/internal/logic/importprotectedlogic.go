// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ImportProtectedLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewImportProtectedLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ImportProtectedLogic {
	return &ImportProtectedLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ImportProtectedLogic) ImportProtected(req *types.ProtectedImport) (resp *types.ProtectedResponse, err error) {
	value, e := l.svcCtx.Changes.ImportProtected(l.ctx, req.Text, req.Reason)
	out, err := items(value, e)
	return convert[types.ProtectedResponse](out, err)
}
