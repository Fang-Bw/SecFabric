// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GuardrailsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGuardrailsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GuardrailsLogic {
	return &GuardrailsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GuardrailsLogic) Guardrails() (resp *types.GuardrailSettings, err error) {
	return convert[types.GuardrailSettings](l.svcCtx.Changes.Settings(l.ctx))
}
