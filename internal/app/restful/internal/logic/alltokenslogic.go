// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AllTokensLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAllTokensLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AllTokensLogic {
	return &AllTokensLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AllTokensLogic) AllTokens() (resp *types.TokensResponse, err error) {
	return convert[types.TokensResponse](items(l.svcCtx.Auth.Tokens(l.ctx, true)))
}
