// Package filter implements the portable FilterSpec without a query-engine dependency.
package filter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/netip"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/JimWen/secfabric/internal/datakind"
)

type Node struct {
	Field    string `json:"field,omitempty"`
	Op       string `json:"op,omitempty"`
	Value    any    `json:"value,omitempty"`
	Logic    string `json:"logic,omitempty"`
	Children []Node `json:"children,omitempty"`
}

func (n *Node) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	type plain Node
	if len(b) > 0 && b[0] == '[' {
		var children []Node
		if err := json.Unmarshal(b, &children); err != nil {
			return err
		}
		for _, c := range children {
			if c.Logic != "" {
				return fmt.Errorf("array shorthand accepts leaves only")
			}
		}
		*n = Node{Logic: "and", Children: children}
		return nil
	}
	var p plain
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	d.DisallowUnknownFields()
	if err := d.Decode(&p); err != nil {
		return err
	}
	*n = Node(p)
	return nil
}
func (n Node) Empty() bool {
	return n.Field == "" && n.Op == "" && n.Logic == "" && len(n.Children) == 0 && n.Value == nil
}
func Validate(n Node, fields map[string]datakind.Field) error {
	if n.Empty() {
		return nil
	}
	leaves := 0
	return validate(n, fields, 1, &leaves, nil)
}
func validate(n Node, fields map[string]datakind.Field, depth int, leaves *int, patterns map[string]*regexp.Regexp) error {
	if depth > 5 {
		return fmt.Errorf("filter depth exceeds 5")
	}
	if n.Logic != "" {
		if (n.Logic != "and" && n.Logic != "or") || len(n.Children) == 0 || n.Field != "" || n.Op != "" || n.Value != nil {
			return fmt.Errorf("invalid filter branch")
		}
		for _, c := range n.Children {
			if err := validate(c, fields, depth+1, leaves, patterns); err != nil {
				return err
			}
		}
		return nil
	}
	*leaves++
	if *leaves > 50 {
		return fmt.Errorf("filter has more than 50 leaves")
	}
	if len(n.Children) > 0 {
		return fmt.Errorf("leaf cannot have children")
	}
	if n.Field == "*" && n.Op == "contains" {
		if _, ok := n.Value.(string); ok {
			return nil
		}
		return fmt.Errorf("full text requires a string")
	}
	f, ok := fields[n.Field]
	if !ok {
		return fmt.Errorf("unknown field %s", n.Field)
	}
	if !datakind.Allows(f.Type, n.Op) {
		return fmt.Errorf("operator %s is not allowed for %s", n.Op, f.Type)
	}
	return validateValue(n, f.Type, patterns)
}
func validateValue(n Node, typ string, patterns map[string]*regexp.Regexp) error {
	fail := func() error { return fmt.Errorf("invalid value for %s", n.Op) }
	switch n.Op {
	case "exists", "not_exists", "is_empty", "is_not_empty", "is_local", "is_public":
		if n.Value != nil {
			return fail()
		}
		return nil
	case "in", "not_in", "between", "not_between", "cidr", "ip_range", "contains", "not_contains", "array_has_any", "array_has_all":
		return validateList(n, typ)
	case "regexp", "not_regexp":
		s, ok := n.Value.(string)
		if !ok || utf8.RuneCountInString(s) > 256 {
			return fail()
		}
		if patterns[s] != nil {
			return nil
		}
		compiled, err := regexp.Compile(s)
		if err != nil {
			return fail()
		}
		if patterns != nil {
			patterns[s] = compiled
		}
		return nil
	case "array_has":
		if !scalar(n.Value) {
			return fail()
		}
		return nil
	default:
		if !datakind.ValidValue(typ, n.Value) {
			return fail()
		}
		return nil
	}
}
func scalar(v any) bool {
	switch v.(type) {
	case string, bool:
		return true
	default:
		_, ok := datakind.Number(v)
		return ok
	}
}

// Leaves returns only eligible top-level AND leaves. Nested branches stay local.
func Leaves(n Node) []Node {
	if n.Empty() {
		return nil
	}
	if n.Logic == "" {
		return []Node{n}
	}
	out := []Node{}
	if n.Logic != "and" {
		return out
	}
	for _, c := range n.Children {
		if c.Logic == "" {
			out = append(out, c)
		}
	}
	return out
}

// Summary deliberately omits all condition values, including full-text terms.
func Summary(n Node) []map[string]string {
	out := []map[string]string{}
	if n.Empty() {
		return out
	}
	if n.Logic == "" {
		return append(out, map[string]string{"field": n.Field, "op": n.Op})
	}
	for _, c := range n.Children {
		out = append(out, Summary(c)...)
	}
	return out
}
func Match(n Node, row map[string]any, fields map[string]datakind.Field) bool {
	return match(n, row, fields, nil)
}
func match(n Node, row map[string]any, fields map[string]datakind.Field, patterns map[string]*regexp.Regexp) bool {
	if n.Empty() {
		return true
	}
	if n.Logic != "" {
		return matchBranch(n, row, fields, patterns)
	}
	if n.Field == "*" {
		return matchText(n, row, fields)
	}
	v := row[n.Field]
	if v == nil {
		return n.Op == "not_exists" || n.Op == "is_empty"
	}
	typ := fields[n.Field].Type
	if !datakind.ValidValue(typ, v) {
		return false
	}
	switch n.Op {
	case "exists":
		return true
	case "not_exists":
		return false
	case "is_empty":
		return v == ""
	case "is_not_empty":
		return v != ""
	case "eq":
		return Compare(typ, v, n.Value) == 0
	case "ne":
		return Compare(typ, v, n.Value) != 0
	case "gt":
		return Compare(typ, v, n.Value) > 0
	case "gte":
		return Compare(typ, v, n.Value) >= 0
	case "lt":
		return Compare(typ, v, n.Value) < 0
	case "lte":
		return Compare(typ, v, n.Value) <= 0
	case "in", "not_in":
		found := anyOf(n.Value, func(x any) bool { return Compare(typ, v, x) == 0 })
		return found == (n.Op == "in")
	case "between", "not_between", "ip_range":
		a, ok := n.Value.([]any)
		if !ok || len(a) != 2 {
			return false
		}
		m := Compare(typ, v, a[0]) >= 0 && Compare(typ, v, a[1]) <= 0
		return m != (n.Op == "not_between")
	case "contains", "not_contains":
		found := anyOf(n.Value, func(x any) bool { return strings.Contains(v.(string), fmt.Sprint(x)) })
		return found == (n.Op == "contains")
	case "startswith":
		return strings.HasPrefix(v.(string), fmt.Sprint(n.Value))
	case "endswith":
		return strings.HasSuffix(v.(string), fmt.Sprint(n.Value))
	case "regexp", "not_regexp":
		pattern, ok := n.Value.(string)
		if !ok {
			pattern = fmt.Sprint(n.Value)
		}
		r := patterns[pattern]
		if patterns == nil {
			var err error
			r, err = regexp.Compile(pattern)
			if err != nil {
				return false
			}
		}
		if r == nil {
			return false
		}
		return r.MatchString(v.(string)) == (n.Op == "regexp")
	case "cidr":
		ip, _ := netip.ParseAddr(v.(string))
		return anyOf(n.Value, func(x any) bool { p, err := netip.ParsePrefix(fmt.Sprint(x)); return err == nil && p.Contains(ip) })
	case "is_local", "is_public":
		ip, _ := netip.ParseAddr(v.(string))
		local := ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast()
		if n.Op == "is_local" {
			return local
		}
		return ip.IsGlobalUnicast() && !local && !ip.IsUnspecified()
	case "array_has":
		return arrayHas(v, n.Value)
	case "array_has_any":
		return anyOf(n.Value, func(x any) bool { return arrayHas(v, x) })
	case "array_has_all":
		a, ok := n.Value.([]any)
		if !ok {
			return false
		}
		for _, x := range a {
			if !arrayHas(v, x) {
				return false
			}
		}
		return true
	}
	return false
}
func anyOf(v any, p func(any) bool) bool {
	a, ok := v.([]any)
	if !ok {
		return false
	}
	for _, x := range a {
		if p(x) {
			return true
		}
	}
	return false
}
func arrayHas(v, target any) bool {
	// Preserve the numeric JSON semantics used before precise filter decoding:
	// 1, 1.0 and 1e0 must match the same numeric array member.
	if _, ok := target.(json.Number); ok {
		if number, valid := datakind.Number(target); valid {
			target = number
		}
	}
	b, err := json.Marshal(target)
	if err != nil {
		return false
	}
	return anyOf(v, func(x any) bool {
		a, err := json.Marshal(x)
		return err == nil && bytes.Equal(a, b)
	})
}

// Compare provides consistent typed ordering, with missing values last.
func Compare(typ string, a, b any) int {
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return 1
	}
	if b == nil {
		return -1
	}
	switch typ {
	case "NUMBER", "INT":
		x, _ := datakind.Number(a)
		y, _ := datakind.Number(b)
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
		return 0
	case "TIME":
		x, _ := datakind.Time(a)
		y, _ := datakind.Time(b)
		return x.Compare(y)
	case "IP":
		x, _ := netip.ParseAddr(fmt.Sprint(a))
		y, _ := netip.ParseAddr(fmt.Sprint(b))
		return x.Unmap().Compare(y.Unmap())
	default:
		return strings.Compare(fmt.Sprint(a), fmt.Sprint(b))
	}
}

func matchBranch(n Node, row map[string]any, fields map[string]datakind.Field, patterns map[string]*regexp.Regexp) bool {
	for _, c := range n.Children {
		m := match(c, row, fields, patterns)
		if n.Logic == "and" && !m {
			return false
		}
		if n.Logic == "or" && m {
			return true
		}
	}
	return n.Logic == "and"
}
func matchText(n Node, row map[string]any, fields map[string]datakind.Field) bool {
	needle, ok := n.Value.(string)
	if !ok {
		return false
	}
	for k, v := range row {
		if text, ok := v.(string); ok && fields[k].Type == "STRING" && strings.Contains(text, needle) {
			return true
		}
	}
	return false
}

func validateList(n Node, typ string) error {
	fail := func() error { return fmt.Errorf("invalid value for %s", n.Op) }
	a, ok := n.Value.([]any)
	if !ok || len(a) == 0 || len(a) > 1000 {
		return fail()
	}
	two := n.Op == "between" || n.Op == "not_between" || n.Op == "ip_range"
	if two && len(a) != 2 {
		return fail()
	}
	for _, v := range a {
		if n.Op == "cidr" {
			s, ok := v.(string)
			if _, err := netip.ParsePrefix(s); !ok || err != nil {
				return fail()
			}
			continue
		}
		if typ == "ARRAY" {
			if !scalar(v) {
				return fail()
			}
			continue
		}
		if !datakind.ValidValue(typ, v) {
			return fail()
		}
	}
	if two && Compare(typ, a[0], a[1]) > 0 {
		return fail()
	}
	if n.Op == "ip_range" {
		from, _ := netip.ParseAddr(a[0].(string))
		to, _ := netip.ParseAddr(a[1].(string))
		if from.Unmap().BitLen() != to.Unmap().BitLen() {
			return fail()
		}
	}
	return nil
}
