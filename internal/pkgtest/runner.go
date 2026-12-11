// Package pkgtest runs package-author tests against an isolated local mock.
package pkgtest

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/executor/mock"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

type CaseResult struct {
	Tags    []string `json:"tags"`
	Name    string   `json:"name"`
	Status  string   `json:"status"`
	Message string   `json:"message,omitempty"`
}
type Report struct {
	Generated int          `json:"generated"`
	Manual    int          `json:"manual"`
	Success   bool         `json:"success"`
	Cases     []CaseResult `json:"cases"`
}

func Run(ctx context.Context, p *pkgspec.Package, filter string) Report {
	report := Report{Success: true, Cases: []CaseResult{}}
	for _, c := range p.Cases {
		if filter != "" && filter != c.Name {
			continue
		}
		result := runCase(ctx, p, c)
		result.Tags = append([]string{}, c.Tags...)
		report.Cases = append(report.Cases, result)
		if result.Status == "FAIL" {
			report.Success = false
		}
	}
	report.CountProvenance()
	if len(report.Cases) == 0 {
		report.Success = false
		report.Cases = append(report.Cases, CaseResult{Name: filter, Status: "FAIL", Message: "no matching offline cases"})
	}
	return report
}
func runCase(ctx context.Context, p *pkgspec.Package, c pkgspec.TestCase) CaseResult {
	if c.Now != "" {
		at, err := time.Parse(time.RFC3339Nano, c.Now)
		if err != nil {
			return failed(c, fmt.Errorf("invalid case clock"))
		}
		ctx = expr.WithNow(ctx, at)
	}

	engine := expr.New(expr.Options{})
	opts := executor.Options{Expressions: engine}
	var server *mock.Server
	copy := *p
	config := map[string]any{}
	for k, v := range c.Config {
		config[k] = v
	}
	if p.Connector.Transport == "sql" {
		sqlOpen, sqlHook, closeSQL, err := NewSQLSandbox(c.SQLMock, nil)
		if err != nil {
			return failed(c, err)
		}
		defer closeSQL()
		opts.SQLOpen = sqlOpen
		opts.SQLQueryHook = sqlHook
		if _, ok := config["host"]; !ok {
			config["host"] = "127.0.0.1"
		}
	} else {
		server = mock.New(c.Mock)
		// Reset the completed private fixture before closing its pooled client.
		defer server.Close()
		// Force the transport base independently of author-supplied config. Offline
		// tests cannot reach a real device even when baseURL is a constant expression.
		copy.Connector.HTTP.BaseURL = server.URL
		config["base_url"] = server.URL
	}
	exec := executor.New(opts)
	defer exec.Close()
	d := executor.Device{ID: c.Name, PackageRef: &copy, Config: config, Secret: c.Secret}
	var result executor.Result
	var err error
	if c.Dataset != "" {
		result, err = runDataset(ctx, exec, d, c)
	} else if c.Capability != "" {
		if def, _ := p.Capability(c.Capability); def.Kind == "mutation" {
			var state runner.MutationState
			state, err = runner.New(exec).Apply(ctx, d, c.Capability, c.Input, nil)
			result.Data = state.Output
			if err == nil && c.Expect.Verify && !state.Verified {
				err = fmt.Errorf("expected successful verification")
			}
			if err == nil && c.Expect.Rollback {
				_, err = runner.New(exec).Rollback(ctx, d, c.Capability, state, nil)
			}
		} else {
			result, err = runner.New(exec).Execute(ctx, d, c.Capability, c.Input, 0)
		}
	} else {
		result, err = exec.Invoke(ctx, d, c.Operation, c.Input)
	}
	if server != nil {
		if failure := server.Verify(); failure != nil {
			if err != nil {
				return failed(c, fmt.Errorf("invocation failed: %w; mock verification failed: %v", err, failure))
			}
			return failed(c, failure)
		}
	}
	if (err == nil) != c.Expect.Success {
		return failed(c, fmt.Errorf("expected success=%t, got %v", c.Expect.Success, err))
	}
	if err != nil {
		return expectedError(c, err)
	}
	values := map[string]any{
		"input": c.Input, "config": config, "output": result.Data,
		"result": map[string]any{
			"data": result.Data, "items": result.Items, "total": result.Total,
			"status": result.Status, "latencyMs": result.LatencyMs,
			"truncated": result.Truncated, "pages": result.Pages,
			"redacted": result.Redacted,
		},
	}
	if err := assert(engine, c.Expect.Assert, values); err != nil {
		return failed(c, err)
	}
	if c.Capability == "" && (c.Probe || c.Operation == p.Probe.Operation) {
		if err := checkProbe(ctx, engine, p.Probe, values); err != nil {
			return failed(c, err)
		}
	}

	return CaseResult{Name: c.Name, Status: "PASS"}
}
func assert(e *expr.Engine, source string, values map[string]any) error {
	if source == "" {
		return nil
	}
	program, err := e.Compile(expr.Assertion, source)
	if err != nil {
		return err
	}
	value, err := program.Eval(context.Background(), values)
	if err != nil {
		return err
	}
	if value != true {
		return fmt.Errorf("assertion returned false or non-boolean")
	}
	return nil
}
func failed(c pkgspec.TestCase, err error) CaseResult {
	return CaseResult{Name: c.Name, Status: "FAIL", Message: executor.Redact(err.Error(), c.Secret).(string)}
}

func expectedError(c pkgspec.TestCase, err error) CaseResult {
	typed, ok := err.(*executor.Error)
	if c.Expect.Code != "" && (!ok || typed.Code != c.Expect.Code) {
		return failed(c, fmt.Errorf("unexpected error code"))
	}
	return CaseResult{Name: c.Name, Status: "PASS"}
}
func checkProbe(ctx context.Context, e *expr.Engine, p pkgspec.Probe, values map[string]any) error {
	if err := assert(e, p.Assert, values); err != nil {
		return err
	}
	if p.VersionExpr == "" {
		return nil
	}
	program, err := e.Compile(expr.Assertion, p.VersionExpr)
	if err != nil {
		return err
	}
	_, err = program.Eval(ctx, values)
	return err
}

// CountProvenance derives counts from cases, including reports persisted before
// the aggregate fields were introduced. Cases without generated tags are manual.
func (r *Report) CountProvenance() {
	r.Generated, r.Manual = 0, 0
	for _, c := range r.Cases {
		if slices.Contains(c.Tags, "generated") {
			r.Generated++
		} else {
			r.Manual++
		}
	}
}
