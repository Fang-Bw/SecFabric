package device

import (
	"context"
	"errors"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ProbeInput struct {
	DeviceID       int64          `json:"deviceId"`
	PackageName    string         `json:"packageName"`
	PackageVersion string         `json:"packageVersion"`
	Config         map[string]any `json:"config"`
	Secrets        map[string]any `json:"secrets"`
}
type ProbeResult struct {
	Success        bool            `json:"success"`
	LatencyMs      int64           `json:"latencyMs"`
	ProductVersion string          `json:"productVersion"`
	Error          *executor.Error `json:"error,omitempty"`
	Redacted       bool            `json:"redacted"`
	InsecureTLS    bool            `json:"insecureTLS"`
}

func Error(err error) *executor.Error {
	if err == nil {
		return nil
	}
	var upstream *executor.Error
	if errors.As(err, &upstream) {
		return upstream
	}
	var safe *auth.Error
	if errors.As(auth.SafeError(err), &safe) {
		return &executor.Error{Code: safe.Code, Message: safe.Message, Details: map[string]any{}}
	}
	return &executor.Error{Code: "SF_INTERNAL", Message: "Device request failed", Details: map[string]any{}}
}
func (s *Service) Invoke(ctx context.Context, id int64, operation string, input map[string]any) (executor.Result, error) {
	row, err := s.Row(ctx, id, rbac.QueryExecute)
	if err != nil {
		return executor.Result{}, err
	}
	d, err := s.Execution(ctx, row)
	if err != nil {
		return executor.Result{}, err
	}
	op, ok := d.PackageRef.Operation(operation)
	if !ok || d.PackageRef.IsHidden(operation) {
		return executor.Result{}, auth.NotFound()
	}
	if op.Kind != "readonly" {
		return executor.Result{}, metastore.Error(409, "SF_MUTATION_REQUIRES_CHANGE", "Mutation requires the governed change workflow")
	}
	result, invokeErr := s.executor.Invoke(ctx, d, operation, input, executor.WithLimit(1000))
	err = s.auth.WithActor(ctx, rbac.QueryExecute, false, func(tx *gorm.DB, p *rbac.Principal) error {
		status := "success"
		if invokeErr != nil {
			status = "failure"
		}
		return metastore.Audit(ctx, tx, p, "query.operation", "device", id, status, map[string]any{"operation": operation, "latencyMs": result.LatencyMs})
	})
	if err != nil {
		return executor.Result{}, err
	}
	return result, invokeErr
}
func (s *Service) Probe(ctx context.Context, input ProbeInput) (ProbeResult, error) {
	if input.DeviceID != 0 {
		return s.savedProbe(ctx, input.DeviceID)
	}
	result, err := s.adhocProbe(ctx, input)
	if err != nil {
		return result, err
	}
	err = s.auth.WithActor(ctx, rbac.DeviceWrite, false, func(tx *gorm.DB, p *rbac.Principal) error {
		return metastore.Audit(ctx, tx, p, "device.probe", "device", 0, map[bool]string{true: "success", false: "failure"}[result.Success], map[string]any{"adHoc": true, "success": result.Success, "latencyMs": result.LatencyMs})
	})
	return result, err
}
func (s *Service) adhocProbe(ctx context.Context, input ProbeInput) (result ProbeResult, err error) {
	start := time.Now()
	defer func() { result.LatencyMs = time.Since(start).Milliseconds() }()
	if _, err := metastore.Require(ctx, rbac.DeviceWrite); err != nil {
		return ProbeResult{}, err
	}
	_, pkg, err := s.registry.Active(ctx, input.PackageName, input.PackageVersion)
	if err != nil {
		return ProbeResult{}, err
	}
	config, values, err := s.prepare(pkg.Connector.Credentials, input.Config, input.Secrets, nil)
	if err != nil {
		return ProbeResult{}, err
	}
	resolved, err := s.envPolicy.Resolve(values)
	if err != nil {
		return ProbeResult{Error: Error(referenceError(err))}, nil
	}
	id := "probe:" + uuid.NewString()
	defer s.executor.Forget(id)
	return s.probe(ctx, executor.Device{ID: id, PackageRef: pkg, Config: config, Secret: resolved}), nil
}
func (s *Service) savedProbe(ctx context.Context, id int64) (ProbeResult, error) {
	row, err := s.Row(ctx, id, rbac.DeviceWrite)
	if err != nil {
		return ProbeResult{}, err
	}
	result := s.ProbeRow(ctx, row)
	err = s.auth.WithActor(ctx, rbac.DeviceWrite, false, func(tx *gorm.DB, p *rbac.Principal) error {
		if _, err := s.scoped(tx, p, id); err != nil {
			return err
		}
		if err := UpdateHealth(tx, row, result); err != nil {
			return err
		}
		return metastore.Audit(ctx, tx, p, "device.probe", "device", id, map[bool]string{true: "success", false: "failure"}[result.Success], map[string]any{"success": result.Success, "latencyMs": result.LatencyMs})
	})
	return result, err
}
func (s *Service) ProbeRow(ctx context.Context, row model.Device) (result ProbeResult) {
	start := time.Now()
	defer func() { result.LatencyMs = time.Since(start).Milliseconds() }()
	d, err := s.Execution(ctx, row)
	if err != nil {
		return ProbeResult{Error: Error(err)}
	}
	return s.probe(ctx, d)
}
func (s *Service) probe(ctx context.Context, d executor.Device) ProbeResult {
	start := time.Now()
	result := ProbeResult{}
	probe := d.PackageRef.Probe
	op, ok := d.PackageRef.Operation(probe.Operation)
	if !ok || op.Kind != "readonly" {
		result.Error = Error(metastore.Error(409, "SF_MUTATION_REQUIRES_CHANGE", "Probe must use a readonly operation"))
		return result
	}
	output, err := s.executor.Invoke(ctx, d, probe.Operation, probe.Input, executor.WithLimit(1))
	result.Redacted = output.Redacted
	result.InsecureTLS = output.InsecureTLS
	if err == nil {
		result.ProductVersion, err = probeAssertions(ctx, d, output)
	}
	result.Success = err == nil
	result.Error = Error(err)
	result.LatencyMs = time.Since(start).Milliseconds()
	return result
}

var probeExpressions = expr.New(expr.Options{})

func probeAssertions(ctx context.Context, d executor.Device, result executor.Result) (string, error) {
	engine := probeExpressions
	values := map[string]any{"config": d.Config, "input": d.PackageRef.Probe.Input, "result": runner.Values(result), "output": result.Data}
	predicate, err := engine.Compile(expr.Assertion, d.PackageRef.Probe.Assert)
	if err != nil {
		return "", metastore.Error(502, "SF_PROBE_ASSERT", "Probe assertion is invalid")
	}
	value, err := predicate.Eval(ctx, values)
	if err != nil || value != true {
		return "", metastore.Error(502, "SF_PROBE_ASSERT", "Device probe assertion failed")
	}
	if d.PackageRef.Probe.VersionExpr == "" {
		return "", nil
	}
	version, err := engine.Compile(expr.Assertion, d.PackageRef.Probe.VersionExpr)
	if err != nil {
		return "", metastore.Error(502, "SF_PROBE_VERSION", "Device version expression is invalid")
	}
	value, err = version.Eval(ctx, values)
	text, ok := value.(string)
	if err != nil || !ok || len(text) > 128 {
		return "", metastore.Error(502, "SF_PROBE_VERSION", "Device version is unavailable")
	}
	return text, nil
}
func UpdateHealth(tx *gorm.DB, row model.Device, result ProbeResult) error {
	status, message := "healthy", ""
	if !result.Success {
		status = "down"
		if result.Error != nil {
			message = result.Error.Code

		}
	}
	if message == "SF_PROBE_ASSERT" || message == "SF_PROBE_VERSION" {
		status = "degraded"
	}
	// Do not overwrite health for a device reconfigured while the probe ran.
	return tx.Model(&model.Device{}).Where("id = ? AND updated_at = ?", row.ID, row.UpdatedAt).Updates(map[string]any{"health_status": status, "health_message": message, "product_version": result.ProductVersion, "last_checked_at": time.Now().UTC()}).Error
}
