// Package pkglive runs bounded, readonly device checks and emits value-free evidence.
package pkglive

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/schema"
	"sigs.k8s.io/yaml"
)

const PageSize = 5
const CaseTimeout = 30 * time.Second

type Case struct {
	Operation  string               `json:"operation,omitempty"`
	Dataset    string               `json:"dataset,omitempty"`
	Capability string               `json:"capability,omitempty"`
	Input      map[string]any       `json:"input,omitempty"`
	InputFrom  map[string]Reference `json:"inputFrom,omitempty"`
	Expect     Expectations         `json:"expect"`
}
type Reference struct {
	Case  int    `json:"case"`
	Field string `json:"field"`
}
type Expectations struct {
	AllowEmpty     bool              `json:"allowEmpty"`
	Fields         map[string]string `json:"fields"`
	OptionalFields map[string]string `json:"optionalFields,omitempty"`
}

var versionPattern = regexp.MustCompile(`^[0-9]+(?:\.[0-9A-Za-z-]+){1,5}$`)

func Cases(p *pkgspec.Package) ([]Case, error) {
	var cases []Case
	names := []string{}
	for name := range p.Files {
		if strings.HasPrefix(name, "tests/live/") && strings.HasSuffix(name, ".yaml") {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		var doc struct {
			Live []Case `json:"live"`
		}
		if yaml.UnmarshalStrict(p.Files[name], &doc) != nil {
			return nil, errors.New("invalid live case definition")
		}
		cases = append(cases, doc.Live...)
	}
	if len(cases) == 0 || len(cases) > 250 {
		return nil, errors.New("live suite must contain 1 to 250 cases")
	}
	for i := range cases {
		if err := preflight(p, &cases[i], i); err != nil {
			return nil, err
		}
	}
	return cases, nil
}
func preflight(p *pkgspec.Package, c *Case, index int) error {
	n := 0
	for _, v := range []string{c.Operation, c.Dataset, c.Capability} {
		if v != "" {
			n++
		}
	}
	if n != 1 {
		return errors.New("live case must select exactly one readonly target")
	}
	if c.Dataset != "" {
		d, ok := p.Dataset(c.Dataset)
		if !ok {
			return errors.New("unknown live dataset")
		}
		c.Operation = d.Operation
	}
	for _, ref := range c.InputFrom {
		if ref.Case < 0 || ref.Case >= index || ref.Field == "" {
			return errors.New("live input reference must select an earlier case field")
		}
	}
	for _, fields := range []map[string]string{c.Expect.Fields, c.Expect.OptionalFields} {
		for _, typ := range fields {
			if !strings.Contains("|string|number|boolean|object|array|", "|"+typ+"|") {
				return errors.New("invalid live field type")
			}
		}
	}
	if c.Capability != "" {
		return checkCapability(p, c)
	}
	o, ok := p.Operation(c.Operation)
	if !ok || o.Kind != "readonly" || p.IsHidden(o.ID) {
		return errors.New("live target must be visible and readonly")
	}
	return nil
}
func checkCapability(p *pkgspec.Package, c *Case) error {
	d, ok := p.Capability(c.Capability)
	if !ok || d.Kind != "readonly" {
		return errors.New("live capability must be readonly")
	}
	for _, b := range p.Bindings {
		if b.Capability != c.Capability {
			continue
		}
		for _, s := range b.Steps {
			o, ok := p.Operation(s.Operation)
			if !ok || o.Kind != "readonly" || p.IsHidden(o.ID) {
				return errors.New("live capability steps must be readonly")
			}
		}
		if len(b.Steps) == 1 {
			c.Operation = b.Steps[0].Operation
		}
		return nil
	}
	return errors.New("live capability is not bound")
}

// Run performs preflight for the complete suite before creating any connection.
// A separate executor boundary rejects mutations even through capability steps.
func Run(ctx context.Context, p *pkgspec.Package, d executor.Device, version string) (pkgspec.LiveReport, error) {
	return RunObserved(ctx, p, d, version, nil)
}

// RunObserved supplies redacted execution results to an optional local cache
// writer. The CLI confines that writer to .cache; reports never receive values.
func RunObserved(ctx context.Context, p *pkgspec.Package, d executor.Device, version string, observe func(int, executor.Result) error) (pkgspec.LiveReport, error) {
	report := pkgspec.LiveReport{ProductVersion: version, SpecDigest: p.LiveDigest(), Success: true, Cases: []pkgspec.LiveResult{}}
	if !versionPattern.MatchString(version) {
		return report, errors.New("product version must be a dotted version")
	}
	cases, err := Cases(p)
	if err != nil {
		return report, err
	}
	d, err = credentialDefaults(p, d)
	if err != nil {
		return report, err
	}
	bounded := boundedPackage(p)
	d.PackageRef = bounded
	d.ID = "live-readonly"
	d.MaxConcurrency = 1
	d.RateLimit = &pkgspec.RateLimit{RPS: 2, Burst: 1}
	e := executor.New(executor.Options{ReadOnly: true})
	defer e.Close()
	previous := make([]liveRecords, 0, len(cases))
	for i, c := range cases {
		r, result, source := runCase(ctx, e, d, c, previous)
		if observe != nil {
			if err := observe(i, result); err != nil {
				return report, errors.New("cannot persist private live cache")
			}
		}
		previous = append(previous, liveRecords{rows: result.Items, source: source})
		report.Cases = append(report.Cases, r)
		report.Success = report.Success && r.Success
	}
	return report, nil
}

func credentialDefaults(p *pkgspec.Package, d executor.Device) (executor.Device, error) {
	return PrepareDevice(p, d)
}

// PrepareDevice applies connector defaults and converts textual numeric config
// according to its schema. Secrets and string identifiers are never coerced.
func PrepareDevice(p *pkgspec.Package, d executor.Device) (executor.Device, error) {
	if p.Connector.Credentials == nil {
		return d, nil
	}
	all := map[string]any{}
	props, _ := p.Connector.Credentials["properties"].(map[string]any)
	for k, v := range d.Config {
		prop, _ := props[k].(map[string]any)
		if text, ok := v.(string); ok && prop["x-sf-secret"] != true && (prop["type"] == "integer" || prop["type"] == "number") {
			number, err := strconv.ParseFloat(text, 64)
			if err != nil {
				return d, errors.New("invalid numeric live configuration")
			}
			v = number
		}
		all[k] = v
	}
	for k, v := range d.Secret {
		all[k] = v
	}
	v, err := schema.Defaults(p.Connector.Credentials, all)
	if err != nil {
		return d, errors.New("invalid live credentials")
	}
	compiled, err := schema.Compile(p.Connector.Credentials)
	if err != nil || compiled.Validate(v) != nil {
		return d, errors.New("live credentials do not satisfy connector schema")
	}
	d.Config = map[string]any{}
	d.Secret = map[string]any{}
	for k, value := range v.(map[string]any) {
		prop, _ := props[k].(map[string]any)
		if prop["x-sf-secret"] == true {
			d.Secret[k] = value
		} else {
			d.Config[k] = value
		}
	}
	return d, nil
}
func boundedPackage(p *pkgspec.Package) *pkgspec.Package {
	copy := *p
	copy.Operations = append([]pkgspec.Operation{}, p.Operations...)
	if copy.Connector.Transport == "sql" {
		copy.Connector.SQL.Timeout = "20s"
		copy.Connector.SQL.MaxResponseBytes = "2MiB"
	} else {
		copy.Connector.HTTP.Timeout = "20s"
		copy.Connector.HTTP.MaxResponseBytes = "2MiB"
	}
	for i, o := range copy.Operations {
		if o.Pagination == nil {
			continue
		}
		page := *o.Pagination
		page.PageSize = PageSize
		page.MaxPages = 1
		copy.Operations[i].Pagination = &page
	}
	return &copy
}

type liveRecords struct{ rows, source []any }

func runCase(parent context.Context, e *executor.Executor, d executor.Device, c Case, previous []liveRecords) (pkgspec.LiveResult, executor.Result, []any) {
	r := pkgspec.LiveResult{Operation: c.Operation, Dataset: c.Dataset, Capability: c.Capability, Fields: map[string]bool{}, RecordOrder: "0"}
	input := map[string]any{}
	for k, v := range c.Input {
		input[k] = v
	}
	for key, ref := range c.InputFrom {
		if len(previous[ref.Case].rows) == 0 {
			r.Success = c.Expect.AllowEmpty
			r.Failure = "dependency_empty"
			return r, executor.Result{}, nil
		}
		v, ok := referenceField(previous[ref.Case], ref.Field)
		if !ok {
			r.Failure = "dependency_field"
			return r, executor.Result{}, nil
		}
		input[key] = v
	}
	ctx, cancel := context.WithTimeout(parent, CaseTimeout)
	defer cancel()
	r.Executed = true
	var result executor.Result
	var err error
	if c.Capability != "" {
		result, err = runner.New(e).Execute(ctx, d, c.Capability, input, PageSize)
	} else {
		result, err = e.Invoke(ctx, d, c.Operation, input, executor.WithLimit(PageSize))
	}
	if err != nil {
		r.Failure = "execution"
		return r, result, nil
	}
	rows := result.Items
	operation, _ := d.PackageRef.Operation(c.Operation)
	scalar := c.Capability == "" && operation.Compose == nil && operation.Response.Items == ""
	if c.Capability != "" {
		object, ok := result.Data.(map[string]any)
		_, hasItems := object["items"]
		scalar = ok && !hasItems
	}
	if scalar && result.Data != nil {
		rows = []any{result.Data}
	}
	source := rows
	r.RecordOrder = recordOrder(len(rows))
	if c.Dataset != "" {
		rows, source = normalize(ctx, d.PackageRef, c.Dataset, rows, &r)
	}
	r.Success = (len(rows) > 0 || c.Expect.AllowEmpty) && r.NormalizationErrors == 0
	for key, typ := range c.Expect.Fields {
		r.Fields[key], _ = checkField(rows, key, typ, false)
		r.Success = r.Success && (r.Fields[key] || (len(rows) == 0 && c.Expect.AllowEmpty))
	}
	for key, typ := range c.Expect.OptionalFields {
		var valid bool
		r.Fields[key], valid = checkField(rows, key, typ, true)
		r.Success = r.Success && valid
	}
	if !r.Success {
		r.Failure = "assertion"
	}
	// References select the same record shape whose fields were asserted. This
	// also makes scalar operation data available to a later dependent case.
	result.Items = rows
	return r, result, source
}
func normalize(ctx context.Context, p *pkgspec.Package, id string, rows []any, r *pkgspec.LiveResult) ([]any, []any) {
	d, _ := p.Dataset(id)
	out, source := []any{}, []any{}
	for _, raw := range rows {
		row, err := d.Normalize(ctx, raw)
		if err != nil {
			r.NormalizationErrors++
			continue
		}
		out = append(out, row)
		source = append(source, raw)
	}
	return out, source
}

// Normalized fields take precedence. Original source rows remain in memory for
// legacy suites, including datasets which do not expose a raw mapping.
func referenceField(records liveRecords, path string) (any, bool) {
	row := records.rows[0]
	if value, ok := field(row, path); ok {
		return value, true
	}
	if object, ok := row.(map[string]any); ok {
		if _, present := object[path]; present {
			return nil, false
		}
	}
	if len(records.source) == 0 {
		return nil, false
	}
	return field(records.source[0], path)
}
func field(row any, path string) (any, bool) {
	if m, ok := row.(map[string]any); ok {
		if v, found := m[path]; found {
			return v, v != nil
		}
	}
	v := row
	for _, key := range strings.Split(path, ".") {
		m, ok := v.(map[string]any)
		if !ok {
			return nil, false
		}
		v, ok = m[key]
		if !ok || v == nil {
			return nil, false
		}
	}
	return v, true
}
func checkField(rows []any, key, typ string, optional bool) (bool, bool) {
	seen := false
	for _, row := range rows {
		v, ok := field(row, key)
		if !ok && optional {
			continue
		}
		if !ok || valueType(v) != typ {
			return false, false
		}
		seen = true
	}
	return seen, true
}
func valueType(v any) string {
	switch v.(type) {
	case string:
		return "string"
	case bool:
		return "boolean"
	case float64, float32, int, int64, json.Number:
		return "number"
	case map[string]any:
		return "object"
	case []any, []string:
		return "array"
	}
	return "unknown"
}
func recordOrder(n int) string {
	if n == 0 {
		return "0"
	}
	if n < 10 {
		return "1-9"
	}
	return fmt.Sprintf("10^%d", len(fmt.Sprint(n))-1)
}
