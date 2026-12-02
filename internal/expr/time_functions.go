package expr

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/common/ast"
	"github.com/google/cel-go/common/types"
	"github.com/google/cel-go/common/types/ref"
)

var utcTokens = map[byte]string{'Y': "2006", 'm': "01", 'd': "02", 'H': "15", 'M': "04", 'S': "05"}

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
