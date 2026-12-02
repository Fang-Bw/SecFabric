// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"github.com/JimWen/secfabric/internal/auth"

	"context"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type OAPIDataSearchLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOAPIDataSearchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OAPIDataSearchLogic {
	return &OAPIDataSearchLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OAPIDataSearchLogic) OAPIDataSearch(req *types.DataSearchRequest) (resp *types.DataSearchResponse, err error) {
	request, err := dataRequest(req)
	if err != nil {
		return nil, err
	}
	if request.Limit > 1000 || request.Limit < 0 {
		return nil, auth.Invalid("OAPI limit must be 1–1000")
	}
	if request.Limit == 0 {
		request.Limit = 1000
	}
	return convert[types.DataSearchResponse](l.svcCtx.DataQuery.Search(l.ctx, request))
}
