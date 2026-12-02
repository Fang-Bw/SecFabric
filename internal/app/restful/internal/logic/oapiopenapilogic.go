// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"github.com/JimWen/secfabric/internal/capability"
	"github.com/JimWen/secfabric/internal/oapi"
	"github.com/JimWen/secfabric/internal/registry"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type OAPIOpenAPILogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOAPIOpenAPILogic(ctx context.Context, svcCtx *svc.ServiceContext) *OAPIOpenAPILogic {
	return &OAPIOpenAPILogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OAPIOpenAPILogic) OAPIOpenAPI() (resp *types.OAPIDocument, err error) {
	entries, err := registry.CapabilityDefinitions(l.svcCtx.DB.WithContext(l.ctx))
	if err != nil {
		return nil, err
	}
	definitions := make([]capability.Definition, len(entries))
	for i, entry := range entries {
		definitions[i] = entry.Definition
	}
	return convert[types.OAPIDocument](oapi.Document(definitions))
}
