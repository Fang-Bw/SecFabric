package expr

import (
	"bytes"
	"crypto/hmac"
	"crypto/md5"  // SFP compatibility function, never used for credential storage.
	"crypto/sha1" // SFP compatibility with device authentication protocols.
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/common/ast"
	"github.com/google/cel-go/common/operators"
	"github.com/google/cel-go/common/types"
	"github.com/google/cel-go/common/types/ref"
	"github.com/google/cel-go/common/types/traits"
)

// CompactJSON is the wire representation used by both signatures and HTTP.
func CompactJSON(v any) ([]byte, error) {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(b.Bytes(), []byte{'\n'}), nil
}
func native(v ref.Val) (any, error) {
	switch x := v.(type) {
	case types.Null:
		return nil, nil
	case traits.Lister:
		return nativeList(x)
	case traits.Mapper:
		return nativeMap(x)
	default:
		return v.Value(), nil
	}
}
func nativeList(list traits.Lister) (any, error) {
	out := []any{}
	it := list.Iterator()
	for it.HasNext() == types.True {
		value, err := native(it.Next())
		if err != nil {
			return nil, err
		}
		out = append(out, value)
	}
	return out, nil
}
func nativeMap(m traits.Mapper) (any, error) {
	out := map[string]any{}
	it := m.Iterator()
	for it.HasNext() == types.True {
		key := it.Next()
		text, ok := key.(types.String)
		if !ok {
			return nil, fmt.Errorf("SF_EXPR_EVAL: object keys must be strings")
		}
		value, err := native(m.Get(key))
		if err != nil {
			return nil, err
		}
		out[string(text)] = value
	}
	return out, nil
}
func stringFunction(name string, fn func(string) (string, error)) cel.EnvOption {
	return cel.Function(name, cel.Overload(name+"_string", []*cel.Type{cel.StringType}, cel.StringType, cel.UnaryBinding(func(v ref.Val) ref.Val {
		s, err := fn(string(v.(types.String)))
		if err != nil {
			return types.NewErr("%s: invalid input", name)
		}
		return types.String(s)
	})))
}
func simpleString(name string, fn func(string) string) cel.EnvOption {
	return stringFunction(name, func(s string) (string, error) { return fn(s), nil })
}
func (e *Engine) functions() []cel.EnvOption {
	options := []cel.EnvOption{
		cel.Macros(cel.GlobalMacro("default", 2, defaultMacro)),
		cel.Function("uuid", cel.Overload("sf_uuid", []*cel.Type{}, cel.StringType, cel.FunctionBinding(func(...ref.Val) ref.Val { return types.String(e.options.UUID()) }))),
		simpleString("sha256Hex", func(s string) string { v := sha256.Sum256([]byte(s)); return hex.EncodeToString(v[:]) }),
		simpleString("sha1Hex", func(s string) string { v := sha1.Sum([]byte(s)); return hex.EncodeToString(v[:]) }),
		simpleString("md5Hex", func(s string) string { v := md5.Sum([]byte(s)); return hex.EncodeToString(v[:]) }),
		simpleString("sha256Base64", func(s string) string { v := sha256.Sum256([]byte(s)); return base64.StdEncoding.EncodeToString(v[:]) }),
		simpleString("md5Base64", func(s string) string { v := md5.Sum([]byte(s)); return base64.StdEncoding.EncodeToString(v[:]) }),
		simpleString("base64Encode", func(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }),
		stringFunction("base64Decode", func(s string) (string, error) { v, err := base64.StdEncoding.DecodeString(s); return string(v), err }),
		simpleString("urlQueryEscape", url.QueryEscape),
		stringFunction("urlCanonicalPath", urlCanonicalPath),
		stringFunction("urlCanonicalQuery", urlCanonicalQuery),
		cel.Function("jsonCompact", cel.Overload("sf_json", []*cel.Type{cel.DynType}, cel.StringType, cel.UnaryBinding(jsonCompact))),
		cel.Function("mergeObjects", cel.Overload("sf_merge_objects", []*cel.Type{cel.MapType(cel.StringType, cel.DynType), cel.MapType(cel.StringType, cel.DynType)}, cel.MapType(cel.StringType, cel.DynType), cel.BinaryBinding(mergeObjects))),
		utcFormatFunction(),
		parseTimeFunction(),
		rsaOAEPFunction(),
		rsaPKCS1Function(),
		aesFunction("aesCBCEncryptHex"),
		aesFunction("aesCBCEncryptBase64"),
	}
	for _, name := range []string{"unixSeconds", "unixMillis", "rfc3339"} {
		options = append(options, timestampFunction(name))
	}
	for _, name := range []string{"hmacSHA256Hex", "hmacSHA256Base64", "hmacSHA1Hex", "hmacSHA1Base64", "hmacMD5Hex", "hmacMD5Base64"} {
		options = append(options, hmacFunction(name))
	}

	return options
}

// The second object's keys win. Neither input map is modified, allowing signed
// parameters to override untrusted query fields before rendering a request.
func mergeObjects(left, right ref.Val) ref.Val {
	out := map[string]any{}
	for _, value := range []ref.Val{left, right} {
		n, err := native(value)
		if err != nil {
			return types.NewErr("mergeObjects: invalid object")
		}
		m, ok := n.(map[string]any)
		if !ok {
			return types.NewErr("mergeObjects: expected object")
		}
		for k, v := range m {
			out[k] = v
		}
	}
	return types.DefaultTypeAdapter.NativeToValue(out)
}

// default uses a presence guard for map fields, so optional schema fields can
// be absent. Other expressions fall back only on null, never on false or zero.
func defaultMacro(f cel.MacroExprFactory, _ ast.Expr, args []ast.Expr) (ast.Expr, *cel.Error) {
	v := args[0]
	present := f.NewCall(operators.NotEquals, f.NewCall("dyn", f.Copy(v)), f.NewLiteral(types.NullValue))
	if v.Kind() == ast.SelectKind {
		s := v.AsSelect()
		present = f.NewCall(operators.LogicalAnd, f.NewPresenceTest(f.Copy(s.Operand()), s.FieldName()), present)
	}
	return f.NewCall(operators.Conditional, present, f.NewCall("dyn", v), f.NewCall("dyn", args[1])), nil
}

func jsonCompact(v ref.Val) ref.Val {
	n, err := native(v)
	if err != nil {
		return types.NewErr("invalid JSON value")
	}
	b, err := CompactJSON(n)
	if err != nil {
		return types.NewErr("invalid JSON value")
	}
	return types.String(b)
}
func timestampFunction(name string) cel.EnvOption {
	result := cel.IntType
	if name == "rfc3339" {
		result = cel.StringType
	}
	binding := func(v ref.Val) ref.Val {
		t := v.(types.Timestamp).Time
		switch name {
		case "unixSeconds":
			return types.Int(t.Unix())
		case "unixMillis":
			return types.Int(t.UnixMilli())
		default:
			return types.String(t.UTC().Format(time.RFC3339))
		}
	}
	return cel.Function(name, cel.Overload("sf_"+name, []*cel.Type{cel.TimestampType}, result, cel.UnaryBinding(binding)))
}
func hmacFunction(name string) cel.EnvOption {
	binding := func(key, msg ref.Val) ref.Val {
		digest := sha256.New
		if strings.HasPrefix(name, "hmacSHA1") {
			digest = sha1.New
		}
		if strings.HasPrefix(name, "hmacMD5") {
			digest = md5.New
		}
		h := hmac.New(digest, []byte(key.(types.String)))
		_, _ = h.Write([]byte(msg.(types.String)))
		if strings.HasSuffix(name, "Hex") {
			return types.String(hex.EncodeToString(h.Sum(nil)))
		}
		return types.String(base64.StdEncoding.EncodeToString(h.Sum(nil)))
	}
	return cel.Function(name, cel.Overload("sf_"+name, []*cel.Type{cel.StringType, cel.StringType}, cel.StringType, cel.BinaryBinding(binding)))
}
