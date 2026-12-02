package executor

import (
	"context"
	"net/url"

	"github.com/JimWen/secfabric/internal/expr"
)

// ValidateEgress is the no-I/O write boundary. It shares exactly the execution
// baseURL evaluation and policy, so package switches cannot bypass validation.
func (e *Executor) ValidateEgress(ctx context.Context, d Device) error {
	if !e.options.Egress.Restricted() {
		return nil
	}
	if d.PackageRef == nil {
		return failure("SF_EGRESS_DENIED", "device package is unavailable", nil)
	}
	vars := map[string]any{"input": map[string]any{}, "config": nonNil(d.Config), "secret": nonNil(d.Secret), "auth": map[string]any{}, "op": map[string]any{}, "now": e.expr.Now()}
	_, err := e.baseURL(ctx, d, vars)
	if err != nil {
		return failure("SF_EGRESS_DENIED", "device baseURL is outside the global egress allowlist or cannot be validated", nil)
	}
	return nil
}

func (e *Executor) baseURL(ctx context.Context, d Device, vars map[string]any) (*url.URL, error) {
	base, err := e.text(ctx, expr.Authentication, d.PackageRef.Connector.HTTP.BaseURL, vars, false)
	if err != nil {
		return nil, err
	}
	target, err := url.Parse(base)
	if err != nil || target.Hostname() == "" || (target.Scheme != "http" && target.Scheme != "https") || target.User != nil || target.RawQuery != "" || target.Fragment != "" {
		return nil, failure("SF_EGRESS_DENIED", "invalid device baseURL", nil)
	}
	if err := e.options.Egress.Check(target); err != nil {
		return nil, failure("SF_EGRESS_DENIED", "device baseURL is outside the global egress allowlist", nil)
	}
	return target, nil
}
