// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"github.com/JimWen/secfabric/internal/change"

	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateGuardrailsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateGuardrailsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateGuardrailsLogic {
	return &UpdateGuardrailsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateGuardrailsLogic) UpdateGuardrails(req *types.GuardrailSettings) (resp *types.Success, err error) {
	// Clients written before the dispatch quota omit both fields; keep the saved values.
	if req.DispatchRateLimit == 0 || req.DispatchRateWindowSeconds == 0 {
		current, err := l.svcCtx.Changes.Settings(l.ctx)
		if err != nil {
			return nil, err
		}
		if req.DispatchRateLimit == 0 {
			req.DispatchRateLimit = current.DispatchRateLimit
		}
		if req.DispatchRateWindowSeconds == 0 {
			req.DispatchRateWindowSeconds = current.DispatchRateWindowSeconds
		}
	}
	return success(l.svcCtx.Changes.UpdateSettings(l.ctx, change.Settings{DispatchRateLimit: req.DispatchRateLimit, DispatchRateWindowSeconds: req.DispatchRateWindowSeconds, Guards: change.PrefixGuards{EscalatePrefixV4: req.Guards.EscalatePrefixV4, RejectPrefixV4: req.Guards.RejectPrefixV4, EscalatePrefixV6: req.Guards.EscalatePrefixV6, RejectPrefixV6: req.Guards.RejectPrefixV6}, MaxTTLHours: req.MaxTTLHours, RateLimit: req.RateLimit, RateWindowSeconds: req.RateWindowSeconds, BatchThreshold: req.BatchThreshold, ApprovalsRequired: req.ApprovalsRequired, AllowSelfApproval: req.AllowSelfApproval, Concurrency: req.Concurrency}))
}
