package pkgtest

import (
	"context"
	"fmt"
	"maps"
	"time"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/executor/mock"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

// ExecuteMockOperation 在本地隔离的 mock 沙箱中单次执行指定只读操作，
// 供 CLI `pkg debug-op --mock-case` 与 `pkg capture --mock-case` 复用同一套模拟运行环境。
func ExecuteMockOperation(ctx context.Context, p *pkgspec.Package, caseName, opID string, inputOverride map[string]any) (executor.Result, map[string]any, error) {
	op, ok := p.Operation(opID)
	if !ok {
		return executor.Result{}, nil, fmt.Errorf("operation %q not found", opID)
	}
	if op.Kind != "readonly" {
		return executor.Result{}, nil, fmt.Errorf("operation %q is not readonly (kind=%s); debug/capture only permit readonly operations", op.ID, op.Kind)
	}

	var matchedCase *pkgspec.TestCase
	for i := range p.Cases {
		if p.Cases[i].Name == caseName {
			matchedCase = &p.Cases[i]
			break
		}
	}
	if matchedCase == nil {
		return executor.Result{}, nil, fmt.Errorf("mock case %q not found", caseName)
	}

	if matchedCase.Now != "" {
		at, err := time.Parse(time.RFC3339Nano, matchedCase.Now)
		if err != nil {
			return executor.Result{}, nil, fmt.Errorf("invalid case clock: %w", err)
		}
		ctx = expr.WithNow(ctx, at)
	}

	engine := expr.New(expr.Options{})
	opts := executor.Options{Expressions: engine}
	copyPkg := *p
	config := map[string]any{}
	maps.Copy(config, matchedCase.Config)
	if p.Connector.Transport == "sql" {
		sqlOpen, sqlHook, closeSQL, err := NewSQLSandbox(matchedCase.SQLMock, nil)
		if err != nil {
			return executor.Result{}, nil, err
		}
		defer closeSQL()
		opts.SQLOpen = sqlOpen
		opts.SQLQueryHook = sqlHook
		if _, exists := config["host"]; !exists {
			config["host"] = "127.0.0.1"
		}
	} else {
		srv := mock.New(matchedCase.Mock)
		defer srv.Close()
		copyPkg.Connector.HTTP.BaseURL = srv.URL
		config["base_url"] = srv.URL
	}

	exec := executor.New(opts)
	defer exec.Close()

	input := map[string]any{}
	maps.Copy(input, matchedCase.Input)
	maps.Copy(input, inputOverride)

	dev := executor.Device{
		ID:         matchedCase.Name,
		PackageRef: &copyPkg,
		Config:     config,
		Secret:     matchedCase.Secret,
	}
	res, err := exec.Invoke(ctx, dev, opID, input)
	return res, input, err
}
