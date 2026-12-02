package mockvendor

import (
	"fmt"
	"strconv"
	"strings"
	"text/scanner"
)

// This bounded parser accepts only the inline GraphQL call shapes authored in
// this adapter. It is a local protocol fixture, not a general GraphQL service.
type graphParser struct {
	scan  scanner.Scanner
	token rune
	err   error
}
type graphCall struct {
	mutation bool
	field    string
	args     map[string]any
}

func parseCall(query string) (graphCall, error) {
	p := &graphParser{}
	p.scan.Init(strings.NewReader(query))
	p.scan.Mode = scanner.ScanIdents | scanner.ScanStrings | scanner.ScanInts
	p.scan.Error = func(_ *scanner.Scanner, _ string) { p.err = fmt.Errorf("invalid GraphQL token") }
	p.next()
	operation := p.scan.TokenText()
	if operation != "query" && operation != "mutation" {
		return graphCall{}, fmt.Errorf("operation required")
	}
	p.next()
	p.take('{')
	if p.token != scanner.Ident {
		return graphCall{}, fmt.Errorf("field required")
	}
	field := p.scan.TokenText()
	p.next()
	args := p.object('(', ')', 0)
	p.selection()
	p.take('}')
	if p.token != scanner.EOF {
		p.err = fmt.Errorf("multiple operations not supported")
	}
	return graphCall{mutation: operation == "mutation", field: field, args: args}, p.err
}
func (p *graphParser) next() { p.token = p.scan.Scan() }
func (p *graphParser) take(want rune) {
	if p.err != nil {
		return
	}
	if p.token != want {
		p.err = fmt.Errorf("unexpected GraphQL token")
		return
	}
	p.next()
}
func (p *graphParser) object(open, close rune, depth int) map[string]any {
	values := map[string]any{}
	p.take(open)
	for p.err == nil && p.token != close && p.token != scanner.EOF {
		if p.token != scanner.Ident {
			p.err = fmt.Errorf("argument name required")
			break
		}
		name := p.scan.TokenText()
		p.next()
		p.take(':')
		value := p.value(depth + 1)
		if _, duplicate := values[name]; duplicate {
			p.err = fmt.Errorf("duplicate argument")
		}
		values[name] = value
		if p.token == ',' {
			p.next()
		}
	}
	p.take(close)
	return values
}
func (p *graphParser) value(depth int) any {
	if depth > 16 {
		p.err = fmt.Errorf("GraphQL nesting limit")
		return nil
	}
	switch p.token {
	case scanner.String:
		value, err := strconv.Unquote(p.scan.TokenText())
		if err != nil {
			p.err = err
		}
		p.next()
		return value
	case scanner.Int:
		value, err := strconv.Atoi(p.scan.TokenText())
		if err != nil {
			p.err = err
		}
		p.next()
		return value
	case '{':
		return p.object('{', '}', depth)
	case '[':
		return p.array(depth)
	default:
		p.err = fmt.Errorf("unsupported argument value")
		return nil
	}
}
func (p *graphParser) array(depth int) []any {
	out := []any{}
	p.take('[')
	for p.err == nil && p.token != ']' && p.token != scanner.EOF {
		out = append(out, p.value(depth+1))
		if p.token == ',' {
			p.next()
		}
	}
	p.take(']')
	return out
}
func (p *graphParser) selection() {
	p.take('{')
	depth := 1
	for p.err == nil && depth > 0 && p.token != scanner.EOF {
		if p.token == '{' {
			depth++
		}
		if p.token == '}' {
			depth--
		}
		if depth > 32 {
			p.err = fmt.Errorf("selection nesting limit")
		}
		p.next()
	}
	if depth != 0 {
		p.err = fmt.Errorf("unterminated selection")
	}
}
