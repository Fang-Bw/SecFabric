package filter

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/JimWen/secfabric/internal/datakind"
)

type Diagnostic struct {
	Position int    `json:"position"`
	Message  string `json:"message"`
}

func (d *Diagnostic) Error() string { return fmt.Sprintf("at %d: %s", d.Position, d.Message) }

type token struct {
	text   string
	pos    int
	end    int
	quoted bool
}

func lex(s string) ([]token, error) {
	out := []token{}
	for i := 0; i < len(s); {
		if unicode.IsSpace(rune(s[i])) {
			i++
			continue
		}
		start := i
		if s[i] == '"' {
			t, next, err := quotedToken(s, i)
			if err != nil {
				return nil, err
			}
			out = append(out, t)
			i = next
			continue
		}
		if strings.ContainsRune("=<>!(),|", rune(s[i])) {
			if strings.HasPrefix(s[i:], "=~") || strings.HasPrefix(s[i:], "!~") {
				return nil, &Diagnostic{i, "unsupported operator; use filter regexp for regular expressions"}
			}
			i = operatorEnd(s, i)
			out = append(out, token{s[start:i], start, i, false})
			continue
		}
		for i < len(s) && !unicode.IsSpace(rune(s[i])) && !strings.ContainsRune("=<>!(),|\"", rune(s[i])) {
			i++
		}
		out = append(out, token{s[start:i], start, i, false})
	}
	return out, nil
}
func Parse(s string, fields map[string]datakind.Field) (Node, error) {
	ts, err := lex(s)
	if err != nil {
		return Node{}, err
	}
	children := []Node{}
	for i := 0; i < len(ts); {
		n, next, err := term(ts, i, fields)
		if err != nil {
			return Node{}, err
		}
		if next < len(ts) && ts[next].pos == ts[next-1].end {
			return Node{}, &Diagnostic{ts[next].pos, "expected whitespace between search terms"}
		}
		children = append(children, n)
		i = next
	}
	if len(children) == 0 {
		return Node{}, nil
	}
	n := Node{Logic: "and", Children: children}
	if err := Validate(n, fields); err != nil {
		return Node{}, &Diagnostic{0, err.Error()}
	}
	return n, nil
}
func term(ts []token, i int, fields map[string]datakind.Field) (Node, int, error) {
	t := ts[i]
	fail := func(msg string) (Node, int, error) { return Node{}, i, &Diagnostic{t.pos, msg} }
	if !t.quoted && (t.text == "OR" || t.text == "AND" || strings.ContainsAny(t.text, "|(),=<>!")) {
		return fail("unsupported search syntax")
	}
	if i+1 >= len(ts) || !strings.Contains(" = != >= <= > < IN ", " "+ts[i+1].text+" ") {
		return Node{Field: "*", Op: "contains", Value: t.text}, i + 1, nil
	}
	f, ok := fields[t.text]
	if !ok {
		return fail("unknown field " + t.text)
	}
	op := ts[i+1].text
	i += 2
	if op == "IN" {
		return listTerm(ts, i, t, f, fields)
	}
	if i >= len(ts) {
		return fail("expected value")
	}
	v, err := parseScalar(ts[i], f.Type)
	if err != nil {
		return fail(err.Error())
	}
	n := Node{Field: t.text, Op: map[string]string{"=": "eq", "!=": "ne", ">=": "gte", "<=": "lte", ">": "gt", "<": "lt"}[op], Value: v}
	if s, ok := v.(string); ok && op == "=" && !ts[i].quoted {
		if f.Type == "IP" && strings.Contains(s, "/") {
			n.Op = "cidr"
			n.Value = []any{s}
		}
		if f.Type == "STRING" && strings.HasSuffix(s, "*") {
			n.Op = "startswith"
			n.Value = strings.TrimSuffix(s, "*")
		}
	}
	if err := Validate(n, fields); err != nil {
		return fail(err.Error())
	}
	return n, i + 1, nil
}
func listTerm(ts []token, i int, t token, f datakind.Field, fields map[string]datakind.Field) (Node, int, error) {
	fail := func() (Node, int, error) { return Node{}, i, &Diagnostic{t.pos, "expected IN (value, ...)"} }
	if i >= len(ts) || ts[i].text != "(" {
		return fail()
	}
	i++
	values := []any{}
	for i < len(ts) {
		v, err := parseScalar(ts[i], f.Type)
		if err != nil {
			return fail()
		}
		values = append(values, v)
		i++
		if i >= len(ts) {
			return fail()
		}
		if ts[i].text == ")" {
			n := Node{Field: t.text, Op: "in", Value: values}
			if err := Validate(n, fields); err != nil {
				return Node{}, i, &Diagnostic{t.pos, err.Error()}
			}
			return n, i + 1, nil
		}
		if ts[i].text != "," {
			return fail()
		}
		i++
	}
	return fail()
}
func parseScalar(t token, typ string) (any, error) {
	switch typ {
	case "INT":
		value := json.Number(t.text)
		if !datakind.ValidValue("INT", value) {
			return nil, fmt.Errorf("expected safe integer")
		}
		return value, nil
	case "NUMBER":
		n, err := strconv.ParseFloat(t.text, 64)
		return n, err
	case "BOOL":
		return strconv.ParseBool(t.text)
	default:
		if !t.quoted && strings.ContainsAny(t.text, "(),|=<>!") {
			return nil, fmt.Errorf("expected scalar")
		}
		return t.text, nil
	}
}
func Text(n Node, fields map[string]datakind.Field) (string, bool) {
	if err := Validate(n, fields); err != nil {
		return "", false
	}
	if n.Empty() {
		return "", true
	}
	nodes := []Node{n}
	if n.Logic == "and" {
		nodes = n.Children
	}
	parts := []string{}
	for _, leaf := range nodes {
		s, ok := leafText(leaf)
		if !ok {
			return "", false
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, " "), true
}
func literal(v any) string {
	if s, ok := v.(string); ok {
		return strconv.Quote(s)
	}
	return fmt.Sprint(v)
}
func leafText(n Node) (string, bool) {
	if n.Logic != "" {
		return "", false
	}
	if n.Field == "*" && n.Op == "contains" {
		return literal(n.Value), true
	}
	ops := map[string]string{"eq": "=", "ne": "!=", "gte": ">=", "gt": ">", "lte": "<=", "lt": "<"}
	if op := ops[n.Op]; op != "" {
		return n.Field + op + literal(n.Value), true
	}
	switch n.Op {
	case "in":
		a, _ := n.Value.([]any)
		v := []string{}
		for _, x := range a {
			v = append(v, literal(x))
		}
		return n.Field + " IN (" + strings.Join(v, ", ") + ")", true
	case "cidr":
		a, _ := n.Value.([]any)
		if len(a) == 1 {
			return n.Field + "=" + fmt.Sprint(a[0]), true
		}
	case "startswith":
		s, _ := n.Value.(string)
		if s != "" && !strings.ContainsAny(s, " \t\n\"|(),=<>!") {
			return n.Field + "=" + s + "*", true
		}
	}
	return "", false
}

func quotedToken(s string, start int) (token, int, error) {
	i := start + 1
	for i < len(s) && s[i] != '"' {
		if s[i] == '\\' {
			i++
		}
		i++
	}
	if i >= len(s) {
		return token{}, i, &Diagnostic{start, "unclosed quote"}
	}
	i++
	value, err := strconv.Unquote(s[start:i])
	if err != nil {
		return token{}, i, &Diagnostic{start, "invalid quoted string"}
	}
	return token{value, start, i, true}, i, nil
}
func operatorEnd(s string, start int) int {
	i := start + 1
	if i < len(s) && s[i] == '=' && strings.ContainsRune("<>!", rune(s[start])) {
		i++
	}
	return i
}
