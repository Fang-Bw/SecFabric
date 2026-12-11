package expr

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/common/ast"
	"github.com/google/cel-go/common/types"
	"github.com/google/cel-go/common/types/ref"
)

var (
	utcTokens = map[byte]string{'Y': "2006", 'm': "01", 'd': "02", 'H': "15", 'M': "04", 'S': "05"}
	// 固定东八区用于解析厂商接口返回的不带时区本地时间字符串，避免依赖宿主机 tzdata。
	cstZone = time.FixedZone("CST", 8*3600)
)

// parseTimeFunction 将厂商多种格式的时间文本或秒/毫秒时间戳解析为标准 UTC RFC3339 字符串；
// 遇到空值、"0" 或 1970 占位日期时返回 null，避免映射阶段因脏占位值整行报错丢弃。
func parseTimeFunction() cel.EnvOption {
	return cel.Function("parseTime", cel.Overload("sf_parseTime", []*cel.Type{cel.DynType}, cel.DynType,
		cel.UnaryBinding(func(v ref.Val) ref.Val {
			t, ok := parseVendorTime(v)
			if !ok {
				return types.NullValue
			}
			return types.String(t.UTC().Format(time.RFC3339))
		})))
}

func parseVendorTime(v ref.Val) (time.Time, bool) {
	if v == nil || v == types.NullValue {
		return time.Time{}, false
	}
	switch x := v.(type) {
	case types.Timestamp:
		if x.Time.Year() <= 1970 {
			return time.Time{}, false
		}
		return x.Time, true
	case types.Int:
		return parseEpochNumber(int64(x))
	case types.Double:
		return parseEpochNumber(int64(x))
	}
	raw := strings.TrimSpace(fmt.Sprint(v.Value()))
	if raw == "" || raw == "0" || strings.HasPrefix(raw, "0000-00-00") || strings.HasPrefix(raw, "1970-01-01") {
		return time.Time{}, false
	}
	// 兼容 360 EPP 等厂商接口偶发的冒号后空格格式（如 "2022-04-28 16: 40: 10"）。
	normalized := strings.Join(strings.Fields(strings.ReplaceAll(raw, ": ", ":")), " ")
	if n, err := strconv.ParseInt(normalized, 10, 64); err == nil {
		return parseEpochNumber(n)
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339} {
		if t, err := time.Parse(layout, normalized); err == nil && t.Year() > 1970 {
			return t, true
		}
	}
	for _, layout := range []string{
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
		"2006/01/02 15:04:05",
		"2006/01/02",
	} {
		if t, err := time.ParseInLocation(layout, normalized, cstZone); err == nil && t.Year() > 1970 {
			return t, true
		}
	}
	return time.Time{}, false
}

func parseEpochNumber(n int64) (time.Time, bool) {
	if n <= 0 {
		return time.Time{}, false
	}
	if n >= 1e12 {
		t := time.UnixMilli(n)
		return t, t.Year() > 1970
	}
	t := time.Unix(n, 0)
	return t, t.Year() > 1970
}

func utcFormatFunction() cel.EnvOption {
	return cel.Function("utcFormat", cel.Overload("sf_utcFormat", []*cel.Type{cel.TimestampType, cel.StringType}, cel.StringType,
		cel.BinaryBinding(func(timestamp, pattern ref.Val) ref.Val {
			formatted, err := formatUTC(timestamp.(types.Timestamp).Time, string(pattern.(types.String)))
			if err != nil {
				return types.NewErr("utcFormat: unsupported pattern")
			}
			return types.String(formatted)
		})))
}

// Requiring a literal makes unsupported directives an import-time error,
// including calls in comprehensions and branches that are not evaluated.
func validateFunctionArguments(root ast.Expr) error {
	var validationErr error
	ast.PreOrderVisit(root, ast.NewExprVisitor(func(node ast.Expr) {
		if validationErr != nil || node.Kind() != ast.CallKind || node.AsCall().FunctionName() != "utcFormat" {
			return
		}
		pattern := node.AsCall().Args()[1]
		if pattern.Kind() != ast.LiteralKind {
			validationErr = fmt.Errorf("utcFormat: pattern must be a string literal")
			return
		}
		_, validationErr = formatUTC(time.Time{}, string(pattern.AsLiteral().(types.String)))
	}))
	return validationErr
}

func formatUTC(timestamp time.Time, pattern string) (string, error) {
	var formatted strings.Builder
	timestamp = timestamp.UTC()
	for i := 0; i < len(pattern); i++ {
		if pattern[i] != '%' {
			formatted.WriteByte(pattern[i])
			continue
		}
		i++
		if i == len(pattern) || utcTokens[pattern[i]] == "" {
			return "", fmt.Errorf("utcFormat: unsupported pattern")
		}
		formatted.WriteString(timestamp.Format(utcTokens[pattern[i]]))
	}
	return formatted.String(), nil
}
