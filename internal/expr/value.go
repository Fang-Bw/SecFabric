package expr

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"
)

// Value is an immutable recursive SFP value/template compiled for one stage.
type Value struct {
	literal  any
	program  *Program
	parts    []*Value
	fields   map[string]*Value
	list     []*Value
	path     bool
	xml      bool
	template bool
}

func (e *Engine) Value(stage Stage, v any, path bool) (*Value, error) {
	switch x := v.(type) {
	case string:
		return e.interpolate(stage, x, path)
	case map[string]any:
		return e.object(stage, x)
	case []any:
		return e.array(stage, x)
	default:
		return &Value{literal: v}, nil
	}
}
func (e *Engine) object(stage Stage, values map[string]any) (*Value, error) {
	if values == nil {
		return &Value{}, nil
	}
	if source, ok := values["$expr"]; ok {
		text, ok := source.(string)
		if !ok || len(values) != 1 {
			return nil, fmt.Errorf("$expr must be the only key and contain a string")
		}
		program, err := e.Compile(stage, text)
		return &Value{program: program}, err
	}
	node := &Value{fields: map[string]*Value{}}
	for key, value := range values {
		child, err := e.Value(stage, value, false)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		node.fields[key] = child
	}
	return node, nil
}
func (e *Engine) array(stage Stage, values []any) (*Value, error) {
	if values == nil {
		return &Value{}, nil
	}
	node := &Value{list: []*Value{}}
	for i, value := range values {
		child, err := e.Value(stage, value, false)
		if err != nil {
			return nil, fmt.Errorf("[%d]: %w", i, err)
		}
		node.list = append(node.list, child)
	}
	return node, nil
}
func (e *Engine) interpolate(stage Stage, s string, path bool) (*Value, error) {
	parts := []*Value{}
	var literal strings.Builder
	flush := func() {
		if literal.Len() > 0 {
			parts = append(parts, &Value{literal: literal.String()})
			literal.Reset()
		}
	}
	for i := 0; i < len(s); {
		if strings.HasPrefix(s[i:], "$${") {
			literal.WriteString("${")
			i += 3
			continue
		}
		if !strings.HasPrefix(s[i:], "${") {
			literal.WriteByte(s[i])
			i++
			continue
		}
		flush()
		end, err := expressionEnd(s, i+2)
		if err != nil {
			return nil, err
		}
		p, err := e.Compile(stage, s[i+2:end])
		if err != nil {
			return nil, err
		}
		parts = append(parts, &Value{program: p})
		i = end + 1
	}
	flush()
	if len(parts) == 1 && parts[0].program != nil && !path {
		return parts[0], nil
	}
	return &Value{parts: parts, path: path, template: true}, nil
}

// Braces in nested object literals and quoted strings are not delimiters.
func expressionEnd(s string, start int) (int, error) {
	depth := 0
	for i := start; i < len(s); i++ {
		end, skipped, err := skipCELToken(s, i)
		if err != nil {
			return 0, err
		}
		if skipped {
			i = end
			continue
		}
		if s[i] == '{' {
			depth++
			continue
		}
		if s[i] != '}' {
			continue
		}
		if depth == 0 {
			return i, nil
		}
		depth--
	}
	return 0, fmt.Errorf("unterminated ${ expression")
}
func quotedEnd(s string, start int) (int, error) {
	delimiter := s[start : start+1]
	triple := strings.Repeat(delimiter, 3)
	if strings.HasPrefix(s[start:], triple) {
		delimiter = triple
	}
	raw := start > 0 && (s[start-1] == 'r' || s[start-1] == 'R')
	for i := start + len(delimiter); i < len(s); i++ {
		if !raw && s[i] == '\\' {
			i++
			continue
		}
		if strings.HasPrefix(s[i:], delimiter) {
			return i + len(delimiter) - 1, nil
		}
	}
	return 0, fmt.Errorf("unterminated CEL string")
}
func (v *Value) Uses(name string) bool {
	if v.program != nil && v.program.Uses(name) {
		return true
	}
	for _, c := range v.parts {
		if c.Uses(name) {
			return true
		}
	}
	for _, c := range v.fields {
		if c.Uses(name) {
			return true
		}
	}
	for _, c := range v.list {
		if c.Uses(name) {
			return true
		}
	}
	return false
}
func (v *Value) Eval(ctx context.Context, vars map[string]any) (any, error) {
	if v.program != nil {
		return v.program.Eval(ctx, vars)
	}
	if v.template {
		return v.evalTemplate(ctx, vars)
	}
	if v.fields != nil {
		return v.evalFields(ctx, vars)
	}
	if v.list != nil {
		return v.evalList(ctx, vars)
	}
	return v.literal, nil
}
func (v *Value) evalTemplate(ctx context.Context, vars map[string]any) (any, error) {
	var b strings.Builder
	for _, c := range v.parts {
		x, err := c.Eval(ctx, vars)
		if err != nil {
			return nil, err
		}
		s := fmt.Sprint(x)
		if v.xml && c.program != nil {
			text, err := xmlScalar(x)
			if err != nil {
				return nil, err
			}
			s = text
		}
		if v.path && c.program != nil {
			s = url.PathEscape(s)
		}
		b.WriteString(s)
	}
	return b.String(), nil
}

func (v *Value) evalFields(ctx context.Context, vars map[string]any) (any, error) {
	out := map[string]any{}
	for k, child := range v.fields {
		value, err := child.Eval(ctx, vars)
		if err != nil {
			return nil, err
		}
		out[k] = value
	}
	return out, nil
}
func (v *Value) evalList(ctx context.Context, vars map[string]any) (any, error) {
	out := []any{}
	for _, child := range v.list {
		value, err := child.Eval(ctx, vars)
		if err != nil {
			return nil, err
		}
		out = append(out, value)
	}
	return out, nil
}

func skipCELToken(s string, i int) (int, bool, error) {
	if strings.HasPrefix(s[i:], "//") {
		end := strings.IndexByte(s[i:], '\n')
		if end < 0 {
			return 0, false, fmt.Errorf("unterminated ${ expression")
		}
		return i + end, true, nil
	}
	if s[i] == '\'' || s[i] == '"' {
		end, err := quotedEnd(s, i)
		return end, true, err
	}
	return i, false, nil
}

// XMLValue preserves literal markup and escapes each scalar interpolation,
// including a template consisting entirely of one expression. A $expr object
// cannot provide raw markup and is rejected.
func (e *Engine) XMLValue(stage Stage, value any) (*Value, error) {
	text, ok := value.(string)
	if !ok {
		return nil, fmt.Errorf("XML body must be a string template")
	}
	compiled, err := e.interpolate(stage, text, false)
	if err != nil {
		return nil, err
	}
	if compiled.program != nil {
		compiled = &Value{parts: []*Value{compiled}, template: true}
	}
	compiled.xml = true
	return compiled, nil
}

func xmlScalar(value any) (string, error) {
	var text string
	switch value.(type) {
	case nil:
		return "", nil
	case string, bool, int, int64, uint64, float64:
		text = fmt.Sprint(value)
	default:
		return "", fmt.Errorf("SF_EXPR_EVAL: XML interpolation requires a scalar")
	}
	if !utf8.ValidString(text) {
		return "", fmt.Errorf("SF_EXPR_EVAL: XML interpolation requires UTF-8 text")
	}
	var escaped strings.Builder
	if err := xml.EscapeText(&escaped, []byte(text)); err != nil {
		return "", fmt.Errorf("SF_EXPR_EVAL: invalid XML text")
	}
	return escaped.String(), nil
}
