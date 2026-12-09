// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type OAPIDeviceDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOAPIDeviceDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OAPIDeviceDetailLogic {
	return &OAPIDeviceDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OAPIDeviceDetailLogic) OAPIDeviceDetail(req *types.OAPIIDRequest) (resp *types.OAPIDeviceDetail, err error) {
	// types.OAPIDeviceDetail intentionally omits config and secrets so OAPI
	// exposes device metadata and support summaries without internal endpoints.
	return convert[types.OAPIDeviceDetail](l.svcCtx.Devices.Get(l.ctx, req.ID))
}
