// Package capability contains the version-one normalized capability dictionary.
package capability

import (
	"embed"
	"encoding/json"
	"sort"
)

//go:embed dict/*.yaml
var files embed.FS

type Definition struct {
	ID     string            `json:"id"`
	Kind   string            `json:"kind"`
	Risk   string            `json:"risk"`
	Effect string            `json:"effect,omitempty"`
	Title  map[string]string `json:"title"`
	Input  map[string]any    `json:"input"`
	Output map[string]any    `json:"output"`
}

// IsCollaboration trusts only the embedded dictionary, never package metadata.
func IsCollaboration(id string) bool {
	d, ok := Lookup(id)
	return ok && d.Kind == "mutation" && d.Effect == "collaboration"
}

// Dictionary entries are embedded JSON-compatible YAML. Decode on access so
// callers cannot mutate shared schema maps.
func Lookup(id string) (Definition, bool) {
	b, err := files.ReadFile("dict/" + id + ".yaml")
	if err != nil {
		return Definition{}, false
	}
	var d Definition
	if json.Unmarshal(b, &d) != nil {
		return Definition{}, false
	}
	return d, true
}
func List() []Definition {
	entries, _ := files.ReadDir("dict")
	out := []Definition{}
	for _, entry := range entries {
		b, _ := files.ReadFile("dict/" + entry.Name())
		var d Definition
		if json.Unmarshal(b, &d) == nil {
			out = append(out, d)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Resolve checks the builtin dictionary first, then the supplied package definitions.
func Resolve(id string, definitions []Definition) (Definition, bool) {
	if d, ok := Lookup(id); ok {
		return d, true
	}
	for _, d := range definitions {
		if d.ID != "" && d.ID == id {
			return d, true
		}
	}
	return Definition{}, false
}
