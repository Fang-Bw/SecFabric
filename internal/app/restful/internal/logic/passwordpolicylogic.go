// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PasswordPolicyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPasswordPolicyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PasswordPolicyLogic {
	return &PasswordPolicyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PasswordPolicyLogic) PasswordPolicy() (resp *types.PasswordPolicyResponse, err error) {
	return convert[types.PasswordPolicyResponse](l.svcCtx.Auth.PasswordPolicy(), nil)
}
