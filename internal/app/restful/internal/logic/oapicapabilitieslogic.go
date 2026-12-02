// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"github.com/JimWen/secfabric/internal/auth"
	"strings"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type OAPICapabilitiesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOAPICapabilitiesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OAPICapabilitiesLogic {
	return &OAPICapabilitiesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OAPICapabilitiesLogic) OAPICapabilities(req *types.OAPIListRequest) (resp *types.OAPICapabilitiesResponse, err error) {
	entries, err := l.svcCtx.Query.Capabilities(l.ctx)
	if err != nil {
		return nil, err
	}
	page, size := req.Page, req.PageSize
	if page == 0 {
		page = 1
	}
	if size == 0 {
		size = 20
	}
	if page < 1 || size < 1 || size > 200 {
		return nil, auth.Invalid("page must be positive and pageSize must be 1–200")
	}
	filtered := entries[:0]
	for _, entry := range entries {
		if req.Keyword == "" || strings.Contains(entry.ID, req.Keyword) {
			filtered = append(filtered, entry)
		}
	}
	total := len(filtered)
	start := total
	if page <= (total/size)+1 {
		start = min((page-1)*size, total)
	}
	return convert[types.OAPICapabilitiesResponse](map[string]any{"items": filtered[start:min(start+size, total)], "total": total}, nil)
}
