// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeletePackageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeletePackageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeletePackageLogic {
	return &DeletePackageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeletePackageLogic) DeletePackage(req *types.IDRequest) (resp *types.Success, err error) {
	return success(l.svcCtx.Registry.Delete(l.ctx, req.ID))
}
