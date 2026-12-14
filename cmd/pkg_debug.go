package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkglive"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/spf13/cobra"
	"sigs.k8s.io/yaml"
)

type pkgDebugOptions struct {
	pkgDir     string
	opID       string
	mockCase   string
	envFile    string
	configFile string
	datasetID  string
	inputJSON  string
	jsonOutput bool
}

type pkgDebugOutput struct {
	Package        string           `json:"package"`
	Operation      string           `json:"operation"`
	Dataset        string           `json:"dataset,omitempty"`
	Status         int              `json:"status"`
	LatencyMs      int64            `json:"latencyMs"`
	Truncated      bool             `json:"truncated"`
	ItemsCount     int              `json:"itemsCount"`
	Data           any              `json:"data,omitempty"`
	Items          []any            `json:"items,omitempty"`
	NormalizedRows []map[string]any `json:"normalizedRows,omitempty"`
	MappingErrors  []string         `json:"mappingErrors,omitempty"`
}

func packageDebugOpCommand() *cobra.Command {
	var opts pkgDebugOptions
	command := &cobra.Command{
		Use:   "debug-op <dir>",
		Short: "Execute a single readonly operation with mock or live credentials for local debugging",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.pkgDir = args[0]
			return runPackageDebugOp(cmd, opts)
		},
	}
	command.Flags().StringVar(&opts.opID, "op", "", "Readonly operation ID to invoke (required)")
	command.Flags().StringVar(&opts.mockCase, "mock-case", "", "Offline test case name supplying mock responses")
	command.Flags().StringVar(&opts.envFile, "env-file", "", "Private local device environment file (JSON/YAML)")
	command.Flags().StringVar(&opts.configFile, "config", "", "Optional config override JSON/YAML file when using --env-file")
	command.Flags().StringVar(&opts.datasetID, "dataset", "", "Optional dataset ID to preview Normalize output and field diagnostics")
	command.Flags().StringVar(&opts.inputJSON, "input", "", "Optional JSON object overriding operation input")
	command.Flags().BoolVar(&opts.jsonOutput, "json", false, "Print machine-readable JSON")
	_ = command.MarkFlagRequired("op")
	return command
}

func runPackageDebugOp(cmd *cobra.Command, opts pkgDebugOptions) error {
	p, op, _, res, err := executeDebugOperation(cmd.Context(), opts)
	if err != nil {
		return err
	}

	out := pkgDebugOutput{
		Package:    fmt.Sprintf("%s@%s", p.Metadata.Name, p.Metadata.Version),
		Operation:  op.ID,
		Dataset:    opts.datasetID,
		Status:     res.Status,
		LatencyMs:  res.LatencyMs,
		Truncated:  res.Truncated,
		ItemsCount: len(res.Items),
		Data:       res.Data,
		Items:      res.Items,
	}

	if opts.datasetID != "" {
		ds, ok := p.Dataset(opts.datasetID)
		if !ok {
			return fmt.Errorf("dataset %q not found in package", opts.datasetID)
		}
		normRows, mapErrs := previewDatasetNormalization(cmd.Context(), ds, res.Items)
		out.NormalizedRows = normRows
		out.MappingErrors = mapErrs
	}

	if opts.jsonOutput {
		encoded, err := json.MarshalIndent(out, "", "  ")
		if err != nil {
			return err
		}
		cmd.Println(string(encoded))
		return nil
	}

	cmd.Printf("Package:   %s\nOperation: %s\nStatus:    %d (latency=%dms, truncated=%t, items=%d)\n",
		out.Package, out.Operation, out.Status, out.LatencyMs, out.Truncated, out.ItemsCount)
	if opts.datasetID != "" {
		cmd.Printf("Dataset:   %s (normalized=%d, mappingErrors=%d)\n", opts.datasetID, len(out.NormalizedRows), len(out.MappingErrors))
		for _, msg := range out.MappingErrors {
			cmd.Printf("  mapping error: %s\n", msg)
		}
	}
	encoded, _ := json.MarshalIndent(out, "", "  ")
	cmd.Println(string(encoded))
	return nil
}

func executeDebugOperation(ctx context.Context, opts pkgDebugOptions) (*pkgspec.Package, pkgspec.Operation, map[string]any, executor.Result, error) {
	if (opts.mockCase == "") == (opts.envFile == "") {
		return nil, pkgspec.Operation{}, nil, executor.Result{}, errors.New("specify exactly one of --mock-case or --env-file")
	}
	p, validation := pkgspec.Load(opts.pkgDir)
	if len(validation.Errors) > 0 {
		return nil, pkgspec.Operation{}, nil, executor.Result{}, fmt.Errorf("package validation failed: %s", validation.String())
	}
	op, ok := p.Operation(opts.opID)
	if !ok {
		return nil, pkgspec.Operation{}, nil, executor.Result{}, fmt.Errorf("operation %q not found", opts.opID)
	}
	if op.Kind != "readonly" {
		return nil, pkgspec.Operation{}, nil, executor.Result{}, fmt.Errorf("operation %q is not readonly (kind=%s); debug/capture only permit readonly operations", op.ID, op.Kind)
	}

	var inputOverride map[string]any
	if strings.TrimSpace(opts.inputJSON) != "" {
		if err := json.Unmarshal([]byte(opts.inputJSON), &inputOverride); err != nil {
			return nil, pkgspec.Operation{}, nil, executor.Result{}, fmt.Errorf("invalid --input JSON: %w", err)
		}
	}

	if opts.mockCase != "" {
		res, usedInput, err := pkgtest.ExecuteMockOperation(ctx, p, opts.mockCase, opts.opID, inputOverride)
		return p, op, usedInput, res, err
	}

	dev, err := pkglive.ReadEnvironment(opts.envFile)
	if err != nil {
		return nil, pkgspec.Operation{}, nil, executor.Result{}, err
	}
	if opts.configFile != "" {
		rawCfg, readErr := os.ReadFile(opts.configFile)
		if readErr != nil {
			return nil, pkgspec.Operation{}, nil, executor.Result{}, readErr
		}
		var cfg map[string]any
		if unmarshalErr := yaml.UnmarshalStrict(rawCfg, &cfg); unmarshalErr != nil {
			return nil, pkgspec.Operation{}, nil, executor.Result{}, fmt.Errorf("invalid --config file: %w", unmarshalErr)
		}
		if dev.Config == nil {
			dev.Config = map[string]any{}
		}
		for k, v := range cfg {
			dev.Config[k] = v
		}
	}
	prepared, err := pkglive.PrepareDevice(p, dev)
	if err != nil {
		return nil, pkgspec.Operation{}, nil, executor.Result{}, err
	}
	exec := executor.New(executor.Options{})
	defer exec.Close()
	if inputOverride == nil {
		inputOverride = map[string]any{}
	}
	callCtx := expr.WithNow(ctx, time.Now().UTC())
	res, err := exec.Invoke(callCtx, prepared, op.ID, inputOverride)
	return p, op, inputOverride, res, err
}

func previewDatasetNormalization(ctx context.Context, d pkgspec.Dataset, items []any) ([]map[string]any, []string) {
	nowCtx := expr.WithNow(ctx, time.Now().UTC())
	rows := make([]map[string]any, 0, len(items))
	var errs []string
	for idx, raw := range items {
		row, err := d.Normalize(nowCtx, raw)
		if err != nil {
			if len(errs) < 10 {
				errs = append(errs, fmt.Sprintf("item[%d]: %s", idx, err.Error()))
			}
			continue
		}
		rows = append(rows, row)
	}
	return rows, errs
}

func resolvePackageCasesDir(pkgDir string) (string, error) {
	info, err := os.Stat(pkgDir)
	if err != nil || !info.IsDir() {
		return "", errors.New("--write requires an unpacked package directory")
	}
	dir := filepath.Join(pkgDir, "tests", "cases")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return dir, nil
}
