// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"github.com/JimWen/secfabric/internal/dispatch"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DispatchRecordsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDispatchRecordsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DispatchRecordsLogic {
	return &DispatchRecordsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DispatchRecordsLogic) DispatchRecords(req *types.DispatchRecordListRequest) (resp *types.DispatchRecordsResponse, err error) {
	var recordID *int64
	if req.RecordID > 0 {
		recordID = &req.RecordID
	}
	return convert[types.DispatchRecordsResponse](l.svcCtx.Dispatch.ListRecords(l.ctx, req.Page, req.PageSize, dispatch.RecordFilter{RecordID: recordID, RuleID: req.RuleID, SourceChangeID: req.SourceChangeID, ChangeID: req.ChangeID, Result: req.Result, From: req.From, To: req.To}))
}
