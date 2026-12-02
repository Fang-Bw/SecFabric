package pkgspec

import (
	"bytes"
	"encoding/json"
)

type LayerDifference struct {
	Kind    string `json:"kind"`
	ID      string `json:"id"`
	Action  string `json:"action"`
	Changed bool   `json:"changed"`
}

// LayerDifferences describes authored overrides without exposing file contents.
func LayerDifferences(upstream, manual map[string][]byte) ([]LayerDifference, error) {
	out := []LayerDifference{}
	for _, g := range []layerGroup{{kind: "operations", field: "operations", key: "id"}, {kind: "capabilities", field: "bindings", key: "capability"}, {kind: "datasets", field: "datasets", key: "id"}} {
		base, err := layerEntries(upstream, g)
		if err != nil {
			return nil, err
		}
		edits, err := layerEntries(manual, g)
		if err != nil {
			return nil, err
		}
		keys := map[string][]byte{}
		for id := range edits {
			keys[id] = nil
		}
		for _, id := range sortedFiles(keys) {
			old, exists := base[id]
			action := "supplement"
			if exists {
				action = "override"
			}
			var a, b bytes.Buffer
			if exists {
				if err := json.Compact(&a, old); err != nil {
					return nil, err
				}
			}
			if err := json.Compact(&b, edits[id]); err != nil {
				return nil, err
			}
			out = append(out, LayerDifference{Kind: g.kind, ID: id, Action: action, Changed: !bytes.Equal(a.Bytes(), b.Bytes())})
		}
	}
	return out, nil
}
