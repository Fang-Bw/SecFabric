// Package query fans readonly capabilities out to authorized device targets.
package query

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/capability"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
	"gorm.io/gorm"
)

type Options struct {
	Concurrency, MaxRows, MaxRowsPerDevice int
	Timeout, DeviceTimeout                 time.Duration
}
type Service struct {
	db      *gorm.DB
	auth    *auth.Service
	devices *device.Service
	runner  *runner.Runner
	options Options
	slots   chan struct{}
}

func New(db *gorm.DB, a *auth.Service, devices *device.Service, exec *executor.Executor, o Options) *Service {
	if o.Concurrency <= 0 {
		o.Concurrency = 16
	}
	if o.MaxRows <= 0 {
		o.MaxRows = 5000
	}
	if o.MaxRowsPerDevice <= 0 {
		o.MaxRowsPerDevice = 1000
	}
	if o.Timeout <= 0 {
		o.Timeout = 30 * time.Second
	}
	if o.DeviceTimeout <= 0 {
		o.DeviceTimeout = 10 * time.Second
	}
	return &Service{db, a, devices, runner.New(exec), o, make(chan struct{}, o.Concurrency)}
}

type Selector struct {
	Labels        map[string]string `json:"labels"`
	ExcludeLabels map[string]string `json:"excludeLabels,omitempty"`
	DeviceIDs     []int64           `json:"deviceIds"`
	DeviceTypes   []string          `json:"deviceTypes"`
}
type Request struct {
	Capability    string         `json:"capability"`
	Selector      Selector       `json:"selector"`
	Input         map[string]any `json:"input"`
	Limit         int            `json:"limit"`
	Timeout       string         `json:"timeout"`
	DeviceTimeout string         `json:"deviceTimeout"`
}
type Summary struct {
	Matched     int `json:"matched"`
	OK          int `json:"ok"`
	Failed      int `json:"failed"`
	Timeout     int `json:"timeout"`
	Unsupported int `json:"unsupported"`
}
type Result struct {
	DeviceID    int64           `json:"deviceId"`
	DeviceName  string          `json:"deviceName"`
	Status      string          `json:"status"`
	LatencyMs   int64           `json:"latencyMs"`
	Data        any             `json:"data,omitempty"`
	Error       *executor.Error `json:"error,omitempty"`
	Truncated   bool            `json:"truncated"`
	Redacted    bool            `json:"redacted"`
	InsecureTLS bool            `json:"insecureTLS"`
}
type Response struct {
	Capability string   `json:"capability"`
	Summary    Summary  `json:"summary"`
	Partial    bool     `json:"partial"`
	Truncated  bool     `json:"truncated"`
	Results    []Result `json:"results"`
	LatencyMs  int64    `json:"latencyMs"`
}

func (s *Service) Execute(ctx context.Context, request Request) (Response, error) {
	started := time.Now()
	response := Response{Capability: request.Capability, Results: []Result{}}
	resolved, _, err := registry.LookupCapability(s.db.WithContext(ctx), request.Capability)
	if err != nil {
		return response, err
	}
	definition, err := runner.Readonly(request.Capability, resolved)
	if err != nil {
		return response, err
	}
	if _, err = runner.Input(definition, request.Input); err != nil {
		return response, err
	}
	totalTimeout, perDevice, limit, err := s.limits(request)
	if err != nil {
		return response, err
	}
	rows, err := s.selectDevices(ctx, request.Selector)
	if err != nil {
		return response, err
	}
	queryCtx, cancel := context.WithTimeout(ctx, totalTimeout)
	defer cancel()
	response.Results = make([]Result, len(rows))
	var group sync.WaitGroup
	for i, row := range rows {
		group.Add(1)
		go func(i int, row model.Device) {
			defer group.Done()
			response.Results[i] = s.executeDevice(queryCtx, row, request, perDevice, min(limit, s.options.MaxRowsPerDevice))
		}(i, row)
	}
	group.Wait()
	summarize(&response, limit)
	response.LatencyMs = time.Since(started).Milliseconds()
	err = s.auth.WithActor(ctx, rbac.QueryExecute, false, func(tx *gorm.DB, p *rbac.Principal) error {
		return metastore.Audit(ctx, tx, p, "query.capability", "capability", 0, "success", map[string]any{"capability": request.Capability, "matched": response.Summary.Matched, "ok": response.Summary.OK, "failed": response.Summary.Failed, "timeout": response.Summary.Timeout, "unsupported": response.Summary.Unsupported, "latencyMs": response.LatencyMs})
	})
	return response, err
}
func (s *Service) limits(r Request) (time.Duration, time.Duration, int, error) {
	total, err := duration(r.Timeout, s.options.Timeout, 120*time.Second)
	if err != nil {
		return 0, 0, 0, err
	}
	per, err := duration(r.DeviceTimeout, s.options.DeviceTimeout, 60*time.Second)
	if err != nil {
		return 0, 0, 0, err
	}
	limit := r.Limit
	if limit == 0 {
		limit = min(500, s.options.MaxRows)
	}
	if limit < 1 || limit > s.options.MaxRows {
		return 0, 0, 0, auth.Invalid("Query limit is outside the configured row budget")
	}
	return total, per, limit, nil
}
func duration(value string, fallback, ceiling time.Duration) (time.Duration, error) {
	if value == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(value)
	if err != nil || d <= 0 || d > ceiling {
		return 0, auth.Invalid("Query timeout is outside the allowed duration range")
	}
	return d, nil
}
func (s *Service) executeDevice(ctx context.Context, row model.Device, request Request, timeout time.Duration, limit int) (result Result) {
	started := time.Now()
	result = Result{DeviceID: row.ID, DeviceName: row.Name, Status: "error"}
	defer func() { result.LatencyMs = time.Since(started).Milliseconds() }()
	supported, err := s.supports(ctx, row, request.Capability)
	if err != nil {
		result.Error = device.Error(err)
		if ctx.Err() != nil {
			result.Status = "timeout"
		}
		return result
	}
	if !supported {
		result.Status = "unsupported"
		result.Error = &executor.Error{Code: "SF_CAPABILITY_UNSUPPORTED", Message: "Device package does not support this capability", Details: map[string]any{}}
		return result
	}
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	case <-ctx.Done():
		result.Status = "timeout"
		result.Error = &executor.Error{Code: "SF_UPSTREAM_TIMEOUT", Message: "Query deadline exceeded", Details: map[string]any{}}
		return result
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	d, err := s.devices.Execution(ctx, row)
	if err != nil {
		result.Error = device.Error(err)
		if ctx.Err() != nil {
			result.Status = "timeout"
		}
		return result
	}
	if _, ok := runner.Binding(d.PackageRef, request.Capability); !ok {
		result.Status = "unsupported"
		result.Error = &executor.Error{Code: "SF_CAPABILITY_UNSUPPORTED", Message: "Device package does not support this capability", Details: map[string]any{}}
		return result
	}
	output, err := s.runner.Execute(ctx, d, request.Capability, request.Input, limit)
	result.LatencyMs = time.Since(started).Milliseconds()
	result.Redacted = output.Redacted
	result.InsecureTLS = output.InsecureTLS
	result.Truncated = output.Truncated
	if err == nil {
		result.Status = "ok"
		result.Data = output.Data
		return result
	}
	result.Error = device.Error(err)
	if ctx.Err() != nil || result.Error.Code == "SF_UPSTREAM_TIMEOUT" {
		result.Status = "timeout"
	}
	return result
}
func summarize(response *Response, limit int) {
	remaining := limit
	response.Summary.Matched = len(response.Results)
	for i := range response.Results {
		result := &response.Results[i]
		response.Truncated = response.Truncated || result.Truncated
		switch result.Status {
		case "ok":
			response.Summary.OK++
		case "timeout":
			response.Summary.Timeout++
		case "unsupported":
			response.Summary.Unsupported++
		default:
			response.Summary.Failed++
		}
		if result.Status != "ok" {
			response.Partial = true
			continue
		}
		object, ok := result.Data.(map[string]any)
		if !ok {
			continue
		}
		items, ok := object["items"].([]any)
		if !ok {
			continue
		}
		if len(items) > remaining {
			object["items"] = items[:remaining]
			result.Truncated = true
		}
		remaining -= min(len(items), remaining)
		response.Truncated = response.Truncated || result.Truncated
	}
	response.Partial = response.Partial || response.Truncated
}
func rowLabels(row model.Device) map[string]string {
	out := map[string]string{}
	_ = json.Unmarshal([]byte(row.Labels), &out)
	return out
}

type Availability struct {
	capability.Definition
	SourcePackages []registry.SourcePackage `json:"sourcePackages"`
	PackageCount   int                      `json:"packageCount"`
	DeviceCount    int                      `json:"deviceCount"`
	Packages       []string                 `json:"packages"`
	Devices        []string                 `json:"devices"`
	DeviceIDs      []int64                  `json:"deviceIds"`
}

// Binding metadata classifies unsupported devices before secrets or slots are used.
func (s *Service) supports(ctx context.Context, row model.Device, capabilityID string) (bool, error) {
	var count int64
	err := s.db.WithContext(ctx).Table("sf_package_binding AS b").Joins("JOIN sf_package AS p ON p.id = b.package_id").Where("p.name = ? AND p.version = ? AND b.capability = ?", row.PackageName, row.PackageVersion, capabilityID).Count(&count).Error
	return count > 0, auth.SafeError(err)
}
