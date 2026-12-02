// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ChangeDevicesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewChangeDevicesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChangeDevicesLogic {
	return &ChangeDevicesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ChangeDevicesLogic) ChangeDevices() (resp *types.ChangeDevicesResponse, err error) {
	value, e := l.svcCtx.Changes.Devices(l.ctx)
	out, err := items(value, e)
	return convert[types.ChangeDevicesResponse](out, err)
}
