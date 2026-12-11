// Package datakind owns the versioned data dictionary and operator vocabulary.
package datakind

import (
	"embed"
	"encoding/json"
	"fmt"
	"math"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"sigs.k8s.io/yaml"
)

//go:embed dict/*.yaml
var files embed.FS

type Localized map[string]string
type EnumValue struct {
	Value any       `json:"value"`
	Title Localized `json:"title"`
}
type Field struct {
	Key           string      `json:"key"`
	Title         Localized   `json:"title"`
	Description   Localized   `json:"description,omitempty"`
	Type          string      `json:"type"`
	Tier          string      `json:"tier"`
	Enum          []EnumValue `json:"enum,omitempty"`
	Facet         bool        `json:"facet"`
	DefaultColumn bool        `json:"default_column"`
	DataTypes     []string    `json:"data_types,omitempty"`
	Operators     []string    `json:"operators"`
}
type Category struct {
	Key   string    `json:"key"`
	Title Localized `json:"title"`
}
type Subtype struct {
	Key            string    `json:"key"`
	Category       string    `json:"category,omitempty"`
	Title          Localized `json:"title"`
	DefaultColumns []string  `json:"default_columns,omitzero"`
}
type Kind struct {
	Key            string     `json:"key"`
	TimeSemantics  string     `json:"time_semantics,omitempty"`
	Title          Localized  `json:"title"`
	Reserved       bool       `json:"reserved"`
	Categories     []Category `json:"categories,omitempty"`
	DataTypes      []Subtype  `json:"data_types"`
	Fields         []Field    `json:"fields"`
	DefaultColumns []string   `json:"default_columns,omitzero"`
}

// Columns returns ordered subtype defaults for one distinct selection, then
// kind defaults, then legacy field flags. All/mixed subtypes use kind defaults.
func (k Kind) Columns(dataTypes ...string) []string {
	columns := k.DefaultColumns
	if len(dataTypes) > 0 && !slices.ContainsFunc(dataTypes, func(value string) bool { return value != dataTypes[0] }) {
		index := slices.IndexFunc(k.DataTypes, func(subtype Subtype) bool { return subtype.Key == dataTypes[0] })
		if index >= 0 && k.DataTypes[index].DefaultColumns != nil {
			columns = k.DataTypes[index].DefaultColumns
		}
	}
	if columns == nil {
		columns = []string{}
		for _, field := range k.Fields {
			if field.DefaultColumn {
				columns = append(columns, field.Key)
			}
		}
	}
	fields := k.FieldMap()
	return slices.DeleteFunc(slices.Clone(columns), func(key string) bool {
		field, ok := fields[key]
		if !ok {
			return true
		}
		if len(dataTypes) == 0 || len(field.DataTypes) == 0 {
			return false
		}
		return !slices.ContainsFunc(dataTypes, func(subtype string) bool { return slices.Contains(field.DataTypes, subtype) })
	})
}

var operators = map[string][]string{
	"STRING": strings.Fields("eq ne in not_in contains not_contains startswith endswith regexp not_regexp exists not_exists is_empty is_not_empty"),
	"NUMBER": strings.Fields("eq ne gt gte lt lte in not_in between not_between exists not_exists"),
	"INT":    strings.Fields("eq ne gt gte lt lte in not_in between not_between exists not_exists"),
	"IP":     strings.Fields("eq ne in not_in cidr ip_range is_local is_public exists not_exists"),
	"TIME":   strings.Fields("gt gte lt lte between"),
	"BOOL":   strings.Fields("eq ne exists not_exists"),
	"ARRAY":  strings.Fields("array_has array_has_any array_has_all"),
	"JSON":   {},
}

func Operators(t string) []string { return append([]string{}, operators[t]...) }
func Allows(t, op string) bool    { return slices.Contains(operators[t], op) }
func (k Kind) FieldMap() map[string]Field {
	out := map[string]Field{}
	for _, f := range k.Fields {
		out[f.Key] = f
	}
	return out
}
func (k Kind) FieldsFor(subtype string) []Field {
	out := []Field{}
	for _, f := range k.Fields {
		if len(f.DataTypes) == 0 || slices.Contains(f.DataTypes, subtype) {
			out = append(out, f)
		}
	}
	return out
}
func (k Kind) HasSubtype(s string) bool {
	if len(k.DataTypes) == 0 {
		return s == ""
	}
	return slices.ContainsFunc(k.DataTypes, func(v Subtype) bool { return v.Key == s })
}
func Load() ([]Kind, error) {
	entries, err := files.ReadDir("dict")
	if err != nil {
		return nil, err
	}
	var common []Field
	b, err := files.ReadFile("dict/common.yaml")
	if err != nil {
		return nil, err
	}
	if err = yaml.UnmarshalStrict(b, &common); err != nil {
		return nil, err
	}
	out := []Kind{}
	seen := map[string]bool{}
	for _, entry := range entries {
		if entry.Name() == "common.yaml" {
			continue
		}
		b, err := files.ReadFile("dict/" + entry.Name())
		if err != nil {
			return nil, err
		}
		var k Kind
		if err = yaml.UnmarshalStrict(b, &k); err != nil {
			return nil, err
		}
		if !k.Reserved {
			k.Fields = append(slices.Clone(common), k.Fields...)
		}
		if seen[k.Key] {
			return nil, fmt.Errorf("duplicate kind %s", k.Key)
		}
		seen[k.Key] = true
		if err = Validate(k); err != nil {
			return nil, err
		}
		for i := range k.Fields {
			k.Fields[i].Operators = Operators(k.Fields[i].Type)
		}
		out = append(out, k)
	}
	return out, nil
}

var builtinOnce sync.Once
var builtins []Kind

func Lookup(key string) (Kind, bool) {
	builtinOnce.Do(func() {
		var err error
		builtins, err = Load()
		if err != nil {
			panic(err)
		}
	})
	kinds := builtins
	for _, k := range kinds {
		if k.Key != key {
			continue
		}
		k.Fields = slices.Clone(k.Fields)
		k.Categories = slices.Clone(k.Categories)
		k.DataTypes = slices.Clone(k.DataTypes)
		for i := range k.DataTypes {
			k.DataTypes[i].DefaultColumns = slices.Clone(k.DataTypes[i].DefaultColumns)
		}
		k.DefaultColumns = slices.Clone(k.DefaultColumns)
		return k, true
	}
	return Kind{}, false
}

var fieldKey = regexp.MustCompile(`^(?:[a-z][a-z0-9_]*|x-[a-z0-9]+(?:-[a-z0-9]+)*\.[a-z0-9_]+(?:\.[a-z0-9_]+)*)$`)

func titles(v Localized) bool {
	return strings.TrimSpace(v["zh"]) != "" && strings.TrimSpace(v["en"]) != ""
}
func Validate(k Kind) error {
	if !fieldKey.MatchString(k.Key) || !titles(k.Title) {
		return fmt.Errorf("invalid kind key or bilingual title")
	}
	seen := map[string]bool{}
	for _, s := range k.DataTypes {
		if !fieldKey.MatchString(s.Key) || !titles(s.Title) || seen[s.Key] {
			return fmt.Errorf("invalid or duplicate subtype")
		}
		seen[s.Key] = true
	}
	seen = map[string]bool{}
	for _, f := range k.Fields {
		if err := ValidateField(f); err != nil {
			return err
		}
		if seen[f.Key] {
			return fmt.Errorf("duplicate field %s", f.Key)
		}
		seen[f.Key] = true
		for _, s := range f.DataTypes {
			if !k.HasSubtype(s) {
				return fmt.Errorf("unknown field subtype")
			}
		}
	}
	if k.Reserved && len(k.Fields) > 0 {
		return fmt.Errorf("reserved kind cannot define fields")
	}
	if err := validateColumns(k.DefaultColumns, k.Fields); err != nil {
		return err
	}
	for _, subtype := range k.DataTypes {
		if err := validateColumns(subtype.DefaultColumns, k.FieldsFor(subtype.Key)); err != nil {
			return fmt.Errorf("subtype %s: %w", subtype.Key, err)
		}
	}
	return nil
}

func validateColumns(columns []string, fields []Field) error {
	available := map[string]bool{}
	for _, field := range fields {
		available[field.Key] = true
	}
	seen := map[string]bool{}
	for _, key := range columns {
		if !available[key] || seen[key] {
			return fmt.Errorf("invalid or duplicate default column %s", key)
		}
		seen[key] = true
	}
	return nil
}

func ValidateField(f Field) error {
	_, validType := operators[f.Type]
	if !fieldKey.MatchString(f.Key) || !validType || !titles(f.Title) || !slices.Contains([]string{"common", "core", "other"}, f.Tier) {
		return fmt.Errorf("invalid field %s", f.Key)
	}
	seen := map[string]bool{}
	for _, v := range f.Enum {
		b, _ := json.Marshal(v.Value)
		key := string(b)
		if !titles(v.Title) || !ValidValue(f.Type, v.Value) || seen[key] {
			return fmt.Errorf("invalid enum on %s", f.Key)
		}
		seen[key] = true
	}
	return nil
}

// ValidValue checks canonical JSON-compatible standard values; null denotes missing.
func ValidValue(t string, v any) bool {
	switch t {
	case "STRING":
		_, ok := v.(string)
		return ok
	case "NUMBER":
		_, ok := Number(v)
		return ok
	case "INT":
		return validInteger(v)
	case "IP":
		s, ok := v.(string)
		_, err := netip.ParseAddr(s)
		return ok && err == nil
	case "TIME":
		_, ok := Time(v)
		return ok
	case "BOOL":
		_, ok := v.(bool)
		return ok
	case "ARRAY":
		_, ok := v.([]any)
		return ok
	case "JSON":
		_, err := json.Marshal(v)
		return err == nil
	}
	return false
}
func Number(v any) (float64, bool) {
	var n float64
	switch x := v.(type) {
	case float64:
		n = x
	case int:
		n = float64(x)
	case int64:
		n = float64(x)
	case json.Number:
		var err error
		n, err = x.Float64()
		if err != nil {
			return 0, false
		}
	default:
		return 0, false
	}
	return n, !math.IsNaN(n) && !math.IsInf(n, 0)
}
func Time(v any) (time.Time, bool) {
	if t, ok := v.(time.Time); ok {
		return t, true
	}
	s, ok := v.(string)
	t, err := time.Parse(time.RFC3339Nano, s)
	return t, ok && err == nil
}
func Markdown(kinds []Kind) string {
	var b strings.Builder
	b.WriteString("# 数据种类字典 v1\n\n由 `GOTOOLCHAIN=local go run ./tools/datakind` 从内置 YAML 生成，请勿手改。\n\n")
	b.WriteString("`INT` 只接受有限整数，范围为 `-9007199254740991` 至 `9007199254740991`（JavaScript 安全整数范围），确保 JSON 与界面之间无整数精度损失。JSON 数值的小数或指数写法（如 `1.0`、`1e3`）仅在精确等于范围内整数时接受。\n\n")
	for _, k := range kinds {
		fmt.Fprintf(&b, "## %s · %s / %s\n\n", k.Key, k.Title["zh"], k.Title["en"])
		if k.Reserved {
			b.WriteString("预留种类。\n\n")
			continue
		}
		b.WriteString("子类：")
		for i, s := range k.DataTypes {
			if i > 0 {
				b.WriteString("、")
			}
			fmt.Fprintf(&b, "`%s`（%s）", s.Key, s.Title["zh"])
		}
		fmt.Fprintf(&b, "\n\n默认列（有序）：`%s`。单一子类优先使用子类默认列，再回退种类默认列与字段标志；全部或多个子类使用种类默认列与字段标志。\n", strings.Join(k.Columns(), "`、`"))
		for _, subtype := range k.DataTypes {
			if subtype.DefaultColumns == nil {
				continue
			}
			fmt.Fprintf(&b, "\n子类 `%s` 默认列（有序）：`%s`。\n", subtype.Key, strings.Join(subtype.DefaultColumns, "`、`"))
		}
		b.WriteString("\n| 字段 | 中文 | English | 类型 | 分层 | 默认列 | 子类 | 运算符 |\n|---|---|---|---|---|---|---|---|\n")
		for _, f := range k.Fields {
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %t | %s | %s |\n", f.Key, f.Title["zh"], f.Title["en"], f.Type, f.Tier, slices.Contains(k.Columns(), f.Key), strings.Join(f.DataTypes, ", "), strings.Join(Operators(f.Type), ", "))
		}
		b.WriteString("\n")
	}
	return b.String()
}

func CommonFields() []Field {
	k, _ := Lookup("event")
	out := []Field{}
	for _, f := range k.Fields {
		if f.Tier == "common" {
			out = append(out, f)
		}
	}
	return out
}

// MigrationError explains renamed built-in kinds instead of silently accepting
// a reserved legacy kind with incompatible dataset semantics.
func MigrationError(key string) error {
	if key == "cloud_config" {
		return fmt.Errorf("cloud_config has been replaced by config; update dataset.kind to config")
	}
	return nil
}
