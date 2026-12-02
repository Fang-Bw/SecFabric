package logic

import (
	"encoding/json"
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"
	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dispatch"
)

func dispatchRule(input *types.DispatchRuleInput) (dispatch.Rule, error) {
	raw, err := json.Marshal(input)
	if err != nil {
		return dispatch.Rule{}, auth.Invalid("Invalid dispatch rule")
	}
	var rule dispatch.Rule
	if err := json.Unmarshal(raw, &rule); err != nil {
		return dispatch.Rule{}, auth.Invalid("Invalid dispatch rule filter or template")
	}
	rule.OrderSpecified = input.Order != nil
	return rule, nil
}
func dispatchRequest(input *types.DispatchRequest) dispatch.Request {
	return dispatch.Request{Kind: input.Kind, Event: input.Event, Reason: input.Reason, IdempotencyKey: input.IdempotencyKey}
}
