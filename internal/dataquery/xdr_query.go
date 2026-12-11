package dataquery

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
)

var xdrCSTZone = time.FixedZone("CST", 8*3600)

// resolveRequestCategories 支持按 XDR 二级分类（categories）展开或收敛三级子类（data_types），
// 同时兼容 XDR 调用方习惯的下划线参数名 data_types。
func resolveRequestCategories(r *Request, k datakind.Kind) error {
	if len(r.DataTypes) == 0 && len(r.DataTypesAlias) > 0 {
		r.DataTypes = slices.Clone(r.DataTypesAlias)
	}
	r.DataTypesAlias = nil
	if len(r.Categories) == 0 {
		return nil
	}
	validCats := make(map[string]bool, len(k.Categories))
	for _, c := range k.Categories {
		validCats[c.Key] = true
	}
	wantCats := make(map[string]bool, len(r.Categories))
	for _, c := range r.Categories {
		if !validCats[c] {
			return auth.Invalid("Unknown data category")
		}
		wantCats[c] = true
	}
	var catSubs []string
	for _, sub := range k.DataTypes {
		if wantCats[sub.Category] {
			catSubs = append(catSubs, sub.Key)
		}
	}
	if len(r.DataTypes) == 0 {
		if len(catSubs) == 0 {
			r.noMatchedSubtypes = true
			return nil
		}
		r.DataTypes = catSubs
		return nil
	}
	for _, sub := range r.DataTypes {
		if !k.HasSubtype(sub) {
			return auth.Invalid("Unknown data subtype")
		}
	}
	var intersected []string
	for _, sub := range r.DataTypes {
		if slices.Contains(catSubs, sub) {
			intersected = append(intersected, sub)
		}
	}
	if len(intersected) == 0 {
		r.DataTypes = nil
		r.noMatchedSubtypes = true
		return nil
	}
	r.DataTypes = intersected
	return nil
}

// translateQueryBuildParams 将 XDR 查询引擎（xdr-engine/pkg/parser_common）的 query_build_params
// 无损翻译为 SecFabric 的可下推 FilterSpec 语法树。
// 之所以将顶层合取条件展平，是因为 Dataset.Plan 与 MissingFilters 只提取顶层 AND 叶子做下推与锚点校验。
func translateQueryBuildParams(groups []QueryBuildParam, fields map[string]datakind.Field) (filter.Node, error) {
	var groupNodes []filter.Node
	for _, g := range groups {
		logic := strings.ToLower(strings.TrimSpace(g.BuildType))
		if logic == "" {
			logic = "and"
		}
		if logic != "and" && logic != "or" {
			return filter.Node{}, fmt.Errorf("invalid build_type %q", g.BuildType)
		}
		if len(g.Filters) == 0 {
			continue
		}
		var children []filter.Node
		for _, item := range g.Filters {
			node, err := translateSingleXDRFilter(item, fields)
			if err != nil {
				return filter.Node{}, err
			}
			children = append(children, node)
		}
		if len(children) == 1 {
			groupNodes = append(groupNodes, children[0])
		} else {
			groupNodes = append(groupNodes, combineNodes(logic, children...))
		}
	}
	if len(groupNodes) == 0 {
		return filter.Node{}, nil
	}
	return combineNodes("and", groupNodes...), nil
}

func translateSingleXDRFilter(f QueryFieldFilter, fields map[string]datakind.Field) (filter.Node, error) {
	key := strings.TrimSpace(f.FieldKey)
	op := strings.TrimSpace(f.OptionKey)
	if key == "*" {
		if (op != "contains" && op != "match") || len(f.Content) != 1 {
			return filter.Node{}, fmt.Errorf("full text filter only supports single-term contains")
		}
		return filter.Node{Field: "*", Op: "contains", Value: f.Content[0]}, nil
	}
	meta, ok := fields[key]
	if !ok {
		return filter.Node{}, fmt.Errorf("unknown field %s", key)
	}

	switch op {
	case "exists", "is not null":
		return filter.Node{Field: key, Op: "exists"}, nil
	case "not exists", "not_exists", "is null":
		return filter.Node{Field: key, Op: "not_exists"}, nil
	case "is empty", "is_empty":
		return filter.Node{Field: key, Op: "is_empty"}, nil
	case "is not empty", "is_not_empty":
		return filter.Node{Field: key, Op: "is_not_empty"}, nil
	case "is public", "is_public":
		return filter.Node{Field: key, Op: "is_public"}, nil
	case "is local", "is_local":
		return filter.Node{Field: key, Op: "is_local"}, nil
	case "is True":
		return filter.Node{Field: key, Op: "eq", Value: true}, nil
	case "is False":
		return filter.Node{Field: key, Op: "eq", Value: false}, nil
	}

	if len(f.Content) == 0 {
		return filter.Node{}, fmt.Errorf("missing content for operator %s on %s", op, key)
	}

	switch op {
	case "=", "eq":
		return translateEqualityFilter(key, meta.Type, f.Content, true)
	case "!=", "ne":
		return translateEqualityFilter(key, meta.Type, f.Content, false)
	case ">", "gt":
		return singleScalarLeaf(key, "gt", meta.Type, f.Content)
	case ">=", "gte":
		return singleScalarLeaf(key, "gte", meta.Type, f.Content)
	case "<", "lt":
		return singleScalarLeaf(key, "lt", meta.Type, f.Content)
	case "<=", "lte":
		return singleScalarLeaf(key, "lte", meta.Type, f.Content)
	case "in":
		return translateInFilter(key, meta.Type, f.Content, true)
	case "not in", "not_in":
		return translateInFilter(key, meta.Type, f.Content, false)
	case "contains", "match":
		return filter.Node{Field: key, Op: "contains", Value: toStringAnySlice(f.Content)}, nil
	case "not contains", "not_contains":
		return filter.Node{Field: key, Op: "not_contains", Value: toStringAnySlice(f.Content)}, nil
	case "startswith", "endswith":
		return translatePrefixSuffix(key, op, f.Content), nil
	case "between", "not between", "not_between":
		targetOp := "between"
		if op != "between" {
			targetOp = "not_between"
		}
		vals, err := coerceXDRSlice(meta.Type, f.Content)
		if err != nil {
			return filter.Node{}, err
		}
		return filter.Node{Field: key, Op: targetOp, Value: vals}, nil
	case "cidr", "ip_range":
		return filter.Node{Field: key, Op: op, Value: toStringAnySlice(f.Content)}, nil
	case "regexp", "not regexp", "not_regexp":
		if len(f.Content) != 1 {
			return filter.Node{}, fmt.Errorf("regexp requires single pattern on %s", key)
		}
		targetOp := "regexp"
		if op != "regexp" {
			targetOp = "not_regexp"
		}
		return filter.Node{Field: key, Op: targetOp, Value: f.Content[0]}, nil
	default:
		return filter.Node{}, fmt.Errorf("unsupported option_key %q on %s", op, key)
	}
}

func translateEqualityFilter(key, fieldType string, content []string, positive bool) (filter.Node, error) {
	if fieldType == "IP" && len(content) == 1 && isCIDR(content[0]) && positive {
		return filter.Node{Field: key, Op: "cidr", Value: []any{content[0]}}, nil
	}
	if fieldType == "ARRAY" && positive {
		if len(content) == 1 {
			return filter.Node{Field: key, Op: "array_has", Value: coerceArrayElement(content[0])}, nil
		}
		return filter.Node{Field: key, Op: "array_has_any", Value: coerceArrayElements(content)}, nil
	}
	if len(content) == 1 {
		v, err := coerceXDRScalar(fieldType, content[0])
		if err != nil {
			return filter.Node{}, err
		}
		op := "eq"
		if !positive {
			op = "ne"
		}
		return filter.Node{Field: key, Op: op, Value: v}, nil
	}
	// XDR 前端对 '=' 多值输入按 OR 展开，等价于 in（且比嵌套 OR 分支更有利于触发设备侧批量下推如 m2s）。
	return translateInFilter(key, fieldType, content, positive)
}

func translateInFilter(key, fieldType string, content []string, positive bool) (filter.Node, error) {
	if fieldType == "ARRAY" && positive {
		return filter.Node{Field: key, Op: "array_has_any", Value: coerceArrayElements(content)}, nil
	}
	if fieldType == "IP" && positive && slices.ContainsFunc(content, isCIDR) {
		allCIDR := true
		for _, c := range content {
			if !isCIDR(c) {
				allCIDR = false
				break
			}
		}
		if allCIDR {
			return filter.Node{Field: key, Op: "cidr", Value: toStringAnySlice(content)}, nil
		}
	}
	vals, err := coerceXDRSlice(fieldType, content)
	if err != nil {
		return filter.Node{}, err
	}
	op := "in"
	if !positive {
		op = "not_in"
	}
	return filter.Node{Field: key, Op: op, Value: vals}, nil
}

func singleScalarLeaf(key, op, fieldType string, content []string) (filter.Node, error) {
	if len(content) != 1 {
		return filter.Node{}, fmt.Errorf("operator %s requires single value on %s", op, key)
	}
	v, err := coerceXDRScalar(fieldType, content[0])
	if err != nil {
		return filter.Node{}, err
	}
	return filter.Node{Field: key, Op: op, Value: v}, nil
}

func translatePrefixSuffix(key, op string, content []string) filter.Node {
	if len(content) == 1 {
		return filter.Node{Field: key, Op: op, Value: content[0]}
	}
	children := make([]filter.Node, 0, len(content))
	for _, c := range content {
		children = append(children, filter.Node{Field: key, Op: op, Value: c})
	}
	return filter.Node{Logic: "or", Children: children}
}

func coerceXDRSlice(fieldType string, content []string) ([]any, error) {
	out := make([]any, 0, len(content))
	for _, raw := range content {
		v, err := coerceXDRScalar(fieldType, raw)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

func coerceXDRScalar(fieldType, raw string) (any, error) {
	trimmed := strings.TrimSpace(raw)
	switch fieldType {
	case "NUMBER", "INT":
		if _, err := strconv.ParseFloat(trimmed, 64); err != nil {
			return nil, fmt.Errorf("invalid numeric filter value %q", raw)
		}
		return json.Number(trimmed), nil
	case "BOOL":
		b, err := strconv.ParseBool(trimmed)
		if err != nil {
			return nil, fmt.Errorf("invalid boolean filter value %q", raw)
		}
		return b, nil
	case "TIME":
		if t, ok := parseXDRFilterTime(trimmed); ok {
			return t.UTC().Format(time.RFC3339Nano), nil
		}
		return trimmed, nil
	default:
		return raw, nil
	}
}

func parseXDRFilterTime(s string) (time.Time, bool) {
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t, true
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil && n > 0 {
		if n >= 1e12 {
			return time.UnixMilli(n), true
		}
		return time.Unix(n, 0), true
	}
	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, s, xdrCSTZone); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func coerceArrayElement(raw string) any {
	return raw
}

func coerceArrayElements(content []string) []any {
	out := make([]any, len(content))
	for i, c := range content {
		out[i] = coerceArrayElement(c)
	}
	return out
}

func toStringAnySlice(content []string) []any {
	out := make([]any, len(content))
	for i, s := range content {
		out[i] = s
	}
	return out
}

func isCIDR(s string) bool {
	_, err := netip.ParsePrefix(strings.TrimSpace(s))
	return err == nil
}

func mergeAndFilters(a, b filter.Node) filter.Node {
	if a.Empty() {
		return b
	}
	if b.Empty() {
		return a
	}
	return combineNodes("and", a, b)
}

func combineNodes(logic string, nodes ...filter.Node) filter.Node {
	var flat []filter.Node
	for _, n := range nodes {
		if n.Empty() {
			continue
		}
		if n.Logic == logic {
			flat = append(flat, n.Children...)
		} else {
			flat = append(flat, n)
		}
	}
	if len(flat) == 0 {
		return filter.Node{}
	}
	if len(flat) == 1 {
		return flat[0]
	}
	return filter.Node{Logic: logic, Children: flat}
}

func validateResultFields(resultFields []string, fields map[string]datakind.Field) error {
	seen := map[string]bool{}
	for _, key := range resultFields {
		if key == "" || seen[key] {
			return auth.Invalid("Invalid or duplicate result_fields entry")
		}
		seen[key] = true
		if _, ok := fields[key]; !ok {
			return auth.Invalid("Unknown result field: " + key)
		}
	}
	return nil
}

// projectRows 对最终返回的响应行做列裁剪与原始报文（raw）按需剥离；
// 始终基于新 map 拷贝裁剪，避免污染会话缓存（cached.Rows）中的完整归一化记录。
func projectRows(rows []map[string]any, resultFields []string, includeRaw *bool) []map[string]any {
	keepRaw := true
	if includeRaw != nil {
		keepRaw = *includeRaw
	} else if len(resultFields) > 0 {
		keepRaw = slices.Contains(resultFields, "raw")
	}
	if len(resultFields) == 0 && keepRaw {
		return rows
	}
	out := make([]map[string]any, len(rows))
	for i, row := range rows {
		if len(resultFields) > 0 {
			projected := make(map[string]any, len(resultFields)+1)
			for _, f := range resultFields {
				if f == "raw" && !keepRaw {
					continue
				}
				if val, exists := row[f]; exists {
					projected[f] = val
				} else {
					projected[f] = nil
				}
			}
			if keepRaw && !slices.Contains(resultFields, "raw") {
				if rawVal, exists := row["raw"]; exists {
					projected["raw"] = rawVal
				}
			}
			out[i] = projected
			continue
		}
		cloned := make(map[string]any, len(row))
		for k, v := range row {
			if k == "raw" && !keepRaw {
				continue
			}
			cloned[k] = v
		}
		out[i] = cloned
	}
	return out
}
