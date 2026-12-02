// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"github.com/JimWen/secfabric/internal/app/restful/internal/httpio"
	"github.com/JimWen/secfabric/internal/auth"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ReadyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewReadyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReadyLogic {
	return &ReadyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ReadyLogic) Ready() (resp *types.Success, err error) {
	pool, err := l.svcCtx.DB.DB()
	if err != nil {
		return nil, auth.SafeError(err)
	}
	if err := pool.PingContext(l.ctx); err != nil {
		return nil, httpio.StatusError(503, "SF_UNAVAILABLE", "Metadata database is unavailable")
	}
	return success(nil)
}
