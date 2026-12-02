package expr

import (
	"fmt"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/common/types"
	"github.com/google/cel-go/common/types/ref"
)

func (e *Engine) enumMap() cel.EnvOption {
	return cel.Function("enumMap", cel.Overload("sf_enumMap", []*cel.Type{cel.StringType, cel.DynType}, cel.DynType, cel.BinaryBinding(func(name, value ref.Val) ref.Val {
		m, ok := e.options.Enums[fmt.Sprint(name.Value())]
		if !ok {
			return types.NewErr("unknown enum mapping")
		}
		v, ok := m[fmt.Sprint(value.Value())]
		if !ok {
			v, ok = m["*"]
		}
		if !ok {
			return types.NewErr("unmapped enum value")
		}
		return types.DefaultTypeAdapter.NativeToValue(v)
	})))
}
