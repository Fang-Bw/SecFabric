package pkgspec

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/expr"
)

type Dataset struct {
	DeviceEvidence
	FieldSource     string                    `json:"fieldSource,omitempty"`
	ID              string                    `json:"id"`
	Kind            string                    `json:"kind"`
	DataTypes       []string                  `json:"data_types"`
	Operation       string                    `json:"operation"`
	RequiresConfig  []string                  `json:"requiresConfig,omitempty"`
	RequiredFilters *RequiredFilters          `json:"requiredFilters,omitempty"`
	Time            DatasetTime               `json:"time"`
	Pushdown        map[string]Pushdown       `json:"pushdown"`
	Limits          DatasetLimits             `json:"limits"`
	Map             map[string]string         `json:"map"`
	Enums           map[string]map[string]any `json:"enums"`
	Collect         *Collect                  `json:"collect,omitempty"`
	compiled        *datasetProgram
}

// RequiredFilters 声明单对象下钻接口（scoped_lookup）必须携带的可下推锚点条件，
// 防止调用方在无过滤条件时误触发全量拉取或上游空参报错。
type RequiredFilters struct {
	AllOf []string `json:"allOf,omitempty"`
	AnyOf []string `json:"anyOf,omitempty"`
}
type DatasetTime struct {
	Field    string         `json:"field"`
	Pushdown map[string]any `json:"pushdown,omitempty"`
}
type DatasetLimits struct {
	MaxRows int    `json:"maxRows"`
	Timeout string `json:"timeout,omitempty"`
}
type Pushdown struct {
	Ops   []string       `json:"ops"`
	Input map[string]any `json:"input"`
}
type Collect struct {
	Cursor   CollectCursor `json:"cursor"`
	Interval string        `json:"interval"`
}
type CollectCursor struct {
	Field string         `json:"field"`
	Input map[string]any `json:"input"`
}
type datasetProgram struct {
	mapping map[string]*expr.Program
	push    map[string]*expr.Value
	time    *expr.Value
	fields  map[string]datakind.Field
}
type Plan struct {
	Input      map[string]any `json:"input"`
	Pushed     []filter.Node  `json:"pushed"`
	Local      filter.Node    `json:"local"`
	TimePushed bool           `json:"timePushed"`
}

func (p *Package) DataKind(key string) (datakind.Kind, bool) {
	return p.DataKindFor(key)
}

func (p *Package) DataKindFor(key string, dataTypes ...string) (datakind.Kind, bool) {
	k, ok := datakind.LookupForDataset(key, dataTypes...)
	for _, ext := range p.DataExtensions {
		if ext.Key != key {
			continue
		}
		if !ok {
			k = ext
			k.Fields = append(datakind.CommonFields(), ext.Fields...)
			ok = true
		} else {
			k.Fields = append(k.Fields, ext.Fields...)
		}
	}
	for i := range k.Fields {
		k.Fields[i].Operators = datakind.Operators(k.Fields[i].Type)
	}
	return k, ok
}
func (p *Package) Dataset(id string) (Dataset, bool) {
	for _, d := range p.Datasets {
		if d.ID == id {
			return d, true
		}
	}
	return Dataset{}, false
}
func validateDatasets(p *Package, r *Report) {
	issue := func(path, msg string) { r.Errors = append(r.Errors, Issue{"datasets.yaml", path, "dataset", msg}) }
	validateExtensions(p, issue)
	seen := map[string]bool{}
	covered := map[string]bool{}
	for _, c := range p.Cases {
		if c.Dataset != "" {
			if _, ok := p.Dataset(c.Dataset); !ok {
				issue("cases.dataset", "unknown dataset")
			}
			if c.Expect.Rows != nil {
				covered[c.Dataset] = true
			}
		}
	}
	for i := range p.Datasets {
		d := &p.Datasets[i]
		path := "datasets." + d.ID
		if d.ID == "" || seen[d.ID] {
			issue(path, "dataset id is empty or duplicated")
		}
		seen[d.ID] = true
		if !covered[d.ID] {
			issue(path, "dataset requires an offline case with expect.rows")
		}
		if err := d.compile(p); err != nil {
			issue(path, err.Error())
		}
	}
}
func validateExtensions(p *Package, issue func(string, string)) {
	seen := map[string]bool{}
	prefix := "x-" + p.Metadata.Vendor + "."
	for _, k := range p.DataExtensions {
		if seen[k.Key] {
			issue("extensions", "duplicate extension kind")
		}
		seen[k.Key] = true
		base, builtin := datakind.Lookup(k.Key)
		if builtin {
			if len(k.DataTypes) > 0 || len(k.Title) > 0 || k.DefaultColumns != nil || base.Reserved {
				issue("extensions", "cannot redefine a builtin kind")
			}
			k.Title = base.Title
		} else {
			if !strings.HasPrefix(k.Key, prefix) {
				issue("extensions", "custom kind must use package vendor prefix")
			}
			if len(k.Fields) == 0 {
				issue("extensions", "custom kind requires fields")
			}
		}
		merged := k
		merged.Fields = append(datakind.CommonFields(), k.Fields...)
		if err := datakind.Validate(merged); err != nil {
			issue("extensions", err.Error())
		}
		for _, f := range k.Fields {
			if !strings.HasPrefix(f.Key, prefix) {
				issue("extensions", "custom fields must use package vendor prefix")
			}
		}
	}
}
func (d *Dataset) compile(p *Package) error {
	if err := datakind.MigrationError(d.Kind); err != nil {
		return err
	}
	k, ok := p.DataKindFor(d.Kind, d.DataTypes...)
	if !ok || k.Reserved {
		return fmt.Errorf("unknown or reserved kind")
	}
	fields := k.FieldMap()
	if len(k.DataTypes) > 0 && len(d.DataTypes) == 0 {
		return fmt.Errorf("data_types is required for this kind")
	}
	seen := map[string]bool{}
	for _, s := range d.DataTypes {
		if !k.HasSubtype(s) || seen[s] {
			return fmt.Errorf("invalid or duplicate subtype")
		}
		seen[s] = true
	}
	op, ok := p.Operation(d.Operation)
	if !ok || op.Kind != "readonly" {
		return fmt.Errorf("dataset operation must reference a readonly operation")
	}
	if d.Map["data_type"] == "" {
		return fmt.Errorf("map requires data_type")
	}
	// 内置字典以 event_time 作为统一时间列；XDR 标准字典使用 process_time/last_time/first_time/update_time。
	if fields["event_time"].Key != "" && fields["process_time"].Key == "" && d.Map["event_time"] == "" {
		return fmt.Errorf("map requires event_time and data_type")
	}
	if !p.legacyStateTime && k.TimeSemantics == "state" {
		validStateTimeField := d.Time.Field == "event_time" || d.Time.Field == "process_time"
		if !validStateTimeField || strings.TrimSpace(d.Map[d.Time.Field]) != "now" || len(d.Time.Pushdown) > 0 {
			return fmt.Errorf("state datasets require %s: now and time.field: event_time|process_time without time pushdown; map vendor times to first_seen / last_seen / updated_time / update_time", d.Time.Field)
		}
	}
	if d.Limits.Timeout != "" {
		duration, err := time.ParseDuration(d.Limits.Timeout)
		if err != nil || duration <= 0 {
			return fmt.Errorf("limits.timeout must be a positive duration")
		}
	}
	properties, _ := p.Connector.Credentials["properties"].(map[string]any)
	required := map[string]bool{}
	for _, key := range d.RequiresConfig {
		property, ok := properties[key].(map[string]any)
		if !ok || property["x-sf-secret"] == true || required[key] {
			return fmt.Errorf("requiresConfig must name distinct non-secret credential fields")
		}
		required[key] = true
	}
	if fields[d.Time.Field].Type != "TIME" || d.Map[d.Time.Field] == "" {
		return fmt.Errorf("time.field must reference a mapped TIME field")
	}
	if d.Limits.MaxRows < 0 {
		return fmt.Errorf("maxRows must be positive")
	}
	if d.Collect != nil {
		interval, err := time.ParseDuration(d.Collect.Interval)
		if err != nil || interval <= 0 || fields[d.Collect.Cursor.Field].Key == "" || len(d.Collect.Cursor.Input) == 0 {
			return fmt.Errorf("invalid collect cursor or interval")
		}
	}
	if d.RequiredFilters != nil {
		if len(d.RequiredFilters.AllOf) == 0 && len(d.RequiredFilters.AnyOf) == 0 {
			return fmt.Errorf("requiredFilters must specify allOf or anyOf")
		}
		for _, f := range append(slices.Clone(d.RequiredFilters.AllOf), d.RequiredFilters.AnyOf...) {
			if _, ok := fields[f]; !ok {
				return fmt.Errorf("requiredFilters references unknown field %s", f)
			}
			if _, ok := d.Pushdown[f]; !ok {
				return fmt.Errorf("requiredFilters field %s must be declared in pushdown", f)
			}
		}
	}
	e := expr.New(expr.Options{Enums: d.Enums})
	c := &datasetProgram{mapping: map[string]*expr.Program{}, push: map[string]*expr.Value{}, fields: fields}
	var err error
	for key, source := range d.Map {
		if _, ok := fields[key]; !ok {
			return fmt.Errorf("unknown map field %s", key)
		}
		c.mapping[key], err = e.Compile(expr.DataMap, source)
		if err != nil {
			return fmt.Errorf("invalid map expression for %s", key)
		}
	}
	for key, push := range d.Pushdown {
		if len(push.Ops) == 0 || len(push.Input) == 0 {
			return fmt.Errorf("empty pushdown")
		}
		for _, op := range push.Ops {
			if !datakind.Allows(fields[key].Type, op) {
				return fmt.Errorf("invalid pushdown operator for %s", key)
			}
		}
		c.push[key], err = e.Value(expr.DataPushdown, push.Input, false)
		if err != nil {
			return fmt.Errorf("invalid pushdown expression for %s", key)
		}
	}
	c.time, err = e.Value(expr.DataPushdown, d.Time.Pushdown, false)
	if err != nil {
		return fmt.Errorf("invalid time pushdown expression")
	}
	d.compiled = c
	return nil
}

// MissingConfig returns names only; values must not reach source diagnostics.
func (d Dataset) MissingConfig(config map[string]any) []string {
	missing := []string{}
	for _, key := range d.RequiresConfig {
		value, exists := config[key]
		if !exists || value == nil || strings.TrimSpace(fmt.Sprint(value)) == "" {
			missing = append(missing, key)
		}
	}
	return missing
}

// Normalize only returns field-level diagnostics: CEL errors may contain record values.
func (d Dataset) Normalize(ctx context.Context, raw any) (map[string]any, error) {
	if d.compiled == nil {
		return nil, fmt.Errorf("dataset is not compiled")
	}
	row := make(map[string]any, len(d.compiled.mapping))
	activation := map[string]any{"r": raw}
	for key, p := range d.compiled.mapping {
		v, err := p.Eval(ctx, activation)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, fmt.Errorf("mapping failed for field %s", key)
		}
		if v != nil && !validMappedValue(d.compiled.fields[key], v) {
			return nil, fmt.Errorf("invalid mapped type for field %s", key)
		}
		if t, ok := datakind.Time(v); d.compiled.fields[key].Type == "TIME" && ok {
			v = t.UTC().Format(time.RFC3339Nano)
		}
		row[key] = v
	}
	timeField := d.Time.Field
	if timeField == "" {
		timeField = "event_time"
	}
	if row[timeField] == nil {
		return nil, fmt.Errorf("missing %s", timeField)
	}
	sub, ok := row["data_type"].(string)
	if !ok || len(d.DataTypes) > 0 && !slices.Contains(d.DataTypes, sub) || len(d.DataTypes) == 0 && sub != "" {
		return nil, fmt.Errorf("invalid mapped data_type")
	}
	return row, nil
}

// Plan never descends into a branch. Conflicting input keys leave that leaf local.
func (d Dataset) Plan(ctx context.Context, n filter.Node, tr filter.TimeRange, disabled bool) (Plan, error) {
	plan := Plan{Input: map[string]any{}, Pushed: []filter.Node{}, Local: n}
	if d.compiled == nil {
		return plan, fmt.Errorf("dataset is not compiled")
	}
	q := map[string]any{"time": map[string]any{"from": tr.From.Format(time.RFC3339Nano), "to": tr.To.Format(time.RFC3339Nano)}}
	if !tr.From.IsZero() && len(d.Time.Pushdown) > 0 {
		v, err := d.compiled.time.Eval(ctx, map[string]any{"q": q})
		if err != nil {
			return plan, fmt.Errorf("time translation failed")
		}
		var ok bool
		plan.Input, ok = v.(map[string]any)
		if !ok {
			return plan, fmt.Errorf("time translation must return an input object")
		}
		plan.TimePushed = true
	}
	if disabled {
		return plan, nil
	}
	for _, leaf := range filter.Leaves(n) {
		push, ok := d.Pushdown[leaf.Field]
		if !ok || !slices.Contains(push.Ops, leaf.Op) {
			continue
		}
		if err := filter.Validate(leaf, d.compiled.fields); err != nil {
			return plan, fmt.Errorf("invalid condition for %s", leaf.Field)
		}
		q["value"], q["op"] = pushdownValue(leaf.Value), leaf.Op
		v, err := d.compiled.push[leaf.Field].Eval(ctx, map[string]any{"q": q})
		if err != nil {
			return plan, fmt.Errorf("condition translation failed for %s", leaf.Field)
		}
		values, ok := v.(map[string]any)
		if !ok {
			return plan, fmt.Errorf("condition translation must return an input object")
		}
		if overlaps(plan.Input, values) {
			continue
		}
		for k, v := range values {
			plan.Input[k] = v
		}
		plan.Pushed = append(plan.Pushed, leaf)
	}
	return plan, nil
}

// Pushdown values have passed field validation, including exact INT bounds.
// CEL expects ordinary numeric values, while the original filter keeps its
// json.Number representation for validation, local matching and serialization.
func pushdownValue(value any) any {
	if values, ok := value.([]any); ok {
		out := make([]any, len(values))
		for i, value := range values {
			out[i] = pushdownValue(value)
		}
		return out
	}
	if _, ok := value.(json.Number); ok {
		if number, valid := datakind.Number(value); valid {
			return number
		}
	}
	return value
}

func overlaps(a, b map[string]any) bool {
	for k := range b {
		if _, ok := a[k]; ok {
			return true
		}
	}
	return false
}

// MissingFilters 检查顶层合取条件中是否已携带 requiredFilters 要求的全部/任一可下推锚点。
func (d Dataset) MissingFilters(n filter.Node) *RequiredFilters {
	if d.RequiredFilters == nil {
		return nil
	}
	satisfied := map[string]bool{}
	for _, leaf := range filter.Leaves(n) {
		push, ok := d.Pushdown[leaf.Field]
		if ok && slices.Contains(push.Ops, leaf.Op) {
			satisfied[leaf.Field] = true
		}
	}
	var missingAll []string
	for _, f := range d.RequiredFilters.AllOf {
		if !satisfied[f] {
			missingAll = append(missingAll, f)
		}
	}
	var missingAny []string
	if len(d.RequiredFilters.AnyOf) > 0 {
		anyOK := false
		for _, f := range d.RequiredFilters.AnyOf {
			if satisfied[f] {
				anyOK = true
				break
			}
		}
		if !anyOK {
			missingAny = slices.Clone(d.RequiredFilters.AnyOf)
		}
	}
	if len(missingAll) == 0 && len(missingAny) == 0 {
		return nil
	}
	return &RequiredFilters{AllOf: missingAll, AnyOf: missingAny}
}

type DatasetSummary struct {
	KindTitle       Localized            `json:"kindTitle"`
	DataTypeTitles  map[string]Localized `json:"dataTypeTitles"`
	RequiredFilters *RequiredFilters     `json:"requiredFilters,omitempty"`
	DeviceEvidence
	FieldSource  string              `json:"fieldSource,omitempty"`
	ID           string              `json:"id"`
	Kind         string              `json:"kind"`
	DataTypes    []string            `json:"dataTypes"`
	Pushdown     map[string][]string `json:"pushdown"`
	MaxRows      int                 `json:"maxRows"`
	TimePushdown bool                `json:"timePushdown"`
}

func (p *Package) DatasetSummaries() []DatasetSummary {
	out := []DatasetSummary{}
	for _, d := range p.Datasets {
		s := DatasetSummary{
			RequiredFilters: d.RequiredFilters,
			DeviceEvidence:  d.DeviceEvidence,
			FieldSource:     d.FieldSource,
			ID:              d.ID,
			Kind:            d.Kind,
			DataTypes:       d.DataTypes,
			Pushdown:        map[string][]string{},
			MaxRows:         d.Limits.MaxRows,
			TimePushdown:    len(d.Time.Pushdown) > 0,
		}
		kind, _ := p.DataKindFor(d.Kind, d.DataTypes...)
		s.KindTitle = kind.Title
		s.DataTypeTitles = map[string]Localized{}
		for _, subtype := range kind.DataTypes {
			s.DataTypeTitles[subtype.Key] = subtype.Title
		}
		for k, v := range d.Pushdown {
			s.Pushdown[k] = v.Ops
		}
		out = append(out, s)
	}
	return out
}

func validMappedValue(f datakind.Field, v any) bool {
	if !datakind.ValidValue(f.Type, v) {
		return false
	}
	if len(f.Enum) == 0 {
		return true
	}
	for _, e := range f.Enum {
		if filter.Compare(f.Type, e.Value, v) == 0 {
			return true
		}
	}
	return false
}
