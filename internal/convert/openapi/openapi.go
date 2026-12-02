// Package openapi converts documented HTTP operations into conservative SFP packages.
package openapi

import (
	"context"
	"fmt"
	"strings"

	"github.com/JimWen/secfabric/internal/convert"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

type Converter struct {
	// KindForOperation is used by documented RPC adapters whose methods are all POST.
	KindForOperation func(method, path string) string
}

func (Converter) Name() string { return "openapi" }

func (converter Converter) Convert(ctx context.Context, src convert.Source, opt convert.Options) (*pkgspec.Package, *convert.Report, error) {
	report := &convert.Report{Converter: "openapi", Source: convert.SourceRef(src), Entries: []convert.Entry{}, Warnings: []string{convert.GeneratedNotice, "Operation kinds are inferred from HTTP methods; review all mutation/L2 classifications.", "Source licensing is not inferred; redistribution requires a separate license review."}}
	data, err := convert.ReadSource(ctx, src)
	if err != nil {
		return nil, report, err
	}
	d, parsed, err := parse(ctx, data)
	if err != nil {
		return nil, report, err
	}
	if opt.Name == "" {
		return nil, report, fmt.Errorf("package name is required")
	}
	p := convert.NewPackage(opt.Name, opt.Vendor, opt.Product, "openapi", report.Source)
	if opt.Version != "" {
		p.Metadata.Version = opt.Version
	}
	p.Metadata.ProductVersions = opt.ProductVersions
	if parsed.Paths == nil {
		return nil, report, fmt.Errorf("OpenAPI paths are required")
	}
	used := map[string]int{}
	var selected *authPlan
	for _, path := range keys(parsed.Paths.Map()) {
		item, resolveErr := d.resolve(obj(obj(d, "paths"), path))
		if resolveErr != nil {
			return nil, report, resolveErr
		}
		for _, method := range keys(parsed.Paths.Value(path).Operations()) {
			raw := obj(item, strings.ToLower(method))
			convertOperation(ctx, d, p, report, used, &selected, path, method, item, raw, converter.KindForOperation)
		}
	}
	report.Auth = p.Connector.Auth.Type
	report.Recount()
	if len(p.Operations) == 0 {
		return nil, report, fmt.Errorf("no safely convertible operations; inspect conversion report")
	}
	if p.Probe.Operation == "" {
		return nil, report, fmt.Errorf("no readonly operation is available for a safe connectivity probe")
	}
	p.Files["README.md"] = []byte(convert.TargetNotice + "\n\n# " + p.Metadata.Name + "\n\n" + convert.GeneratedNotice + "\n\nKinds are inferred from HTTP methods; mutation operations are L2 and require review. Credentials and base_url are configured per device. No device was contacted during conversion.\n")
	loaded, err := convert.Finalize(ctx, p, report)
	return loaded, report, err
}

func convertOperation(ctx context.Context, d document, p *pkgspec.Package, report *convert.Report, used map[string]int, selected **authPlan, path, method string, item, raw map[string]any, kindForOperation func(string, string) string) {
	entry := convert.Entry{Source: method + " " + path, Status: convert.Unsupported}
	auth, err := security(d, raw)
	if err != nil {
		entry.Category = classify(err)
		entry.Reason = err.Error()
		report.Entries = append(report.Entries, entry)
		return
	}
	if *selected != nil && (*selected).key != auth.key {
		entry.Category = convert.Auth
		entry.Reason = "operation authentication differs from the package connector"
		report.Entries = append(report.Entries, entry)
		return
	}
	name := str(raw, "operationId")
	if name == "" {
		name = method + " " + path
	}
	base := NormalizeID(name)
	id := base
	for suffix := 2; used[id] > 0; suffix++ {
		id = fmt.Sprintf("%s.%d", base, suffix)
	}
	used[id] = 1
	op, err := d.operation(path, method, id, item, raw)
	if err == nil && kindForOperation != nil {
		op.Kind = kindForOperation(method, path)
		op.Risk = "L2"
		op.Idempotent = false
		if op.Kind == "readonly" {
			op.Risk = "L0"
			op.Idempotent = true
		}
	}
	if err == nil {
		err = addOperation(ctx, p, op, auth, selected, report)
	}
	if err != nil {
		entry.Category = classify(err)
		entry.Reason = err.Error()
		report.Entries = append(report.Entries, entry)
		return
	}
	entry.Status = convert.Converted
	entry.Operation = id
	entry.Reason = "kind inferred: " + op.Kind + " / " + op.Risk + "; review required"
	report.Entries = append(report.Entries, entry)
}

func addOperation(_ context.Context, p *pkgspec.Package, op pkgspec.Operation, auth authPlan, selected **authPlan, report *convert.Report) error {
	value, err := sample(op.Input)
	if err != nil {
		return err
	}
	input, ok := value.(map[string]any)
	if !ok {
		return unsupported(convert.Schema, "operation input must be an object")
	}
	response := pkgspec.MockResponse{Status: 200, Body: map[string]any{}}
	if op.Output != nil {
		response.Body, err = sample(op.Output)
		if err != nil {
			return err
		}
	}
	if *selected == nil {
		applyAuth(p, auth)
	}
	c, err := convert.NewGeneratedCase(p, op, input, response)
	if err != nil {
		return err
	}
	if *selected == nil {
		*selected = &auth
	}
	p.Operations = append(p.Operations, op)
	p.Cases = append(p.Cases, c)
	if p.Probe.Operation == "" && op.Kind == "readonly" {
		p.Probe = pkgspec.Probe{Operation: op.ID, Input: input, Assert: "result.status >= 200 && result.status < 300"}
	}
	report.Entries = append(report.Entries, convert.Entry{Source: op.SourceRef, Operation: op.ID, Status: convert.GeneratedCase, Reason: convert.GeneratedNotice})
	return nil
}
