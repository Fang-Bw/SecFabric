package filter

import (
	"maps"
	"regexp"
	"slices"

	"github.com/JimWen/secfabric/internal/datakind"
)

// Matcher is a validated filter snapshot safe for concurrent row evaluation.
// Regular expressions are compiled once per distinct pattern during Compile.
type Matcher struct {
	node     Node
	fields   map[string]datakind.Field
	patterns map[string]*regexp.Regexp
}

func Compile(n Node, fields map[string]datakind.Field) (*Matcher, error) {
	patterns := map[string]*regexp.Regexp{}
	leaves := 0
	if !n.Empty() {
		if err := validate(n, fields, 1, &leaves, patterns); err != nil {
			return nil, err
		}
	}
	return &Matcher{node: snapshot(n), fields: maps.Clone(fields), patterns: patterns}, nil
}

func (m *Matcher) Match(row map[string]any) bool {
	return match(m.node, row, m.fields, m.patterns)
}

func snapshot(n Node) Node {
	n.Children = slices.Clone(n.Children)
	for i, child := range n.Children {
		n.Children[i] = snapshot(child)
	}
	if values, ok := n.Value.([]any); ok {
		n.Value = slices.Clone(values)
	}
	return n
}
