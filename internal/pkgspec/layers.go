package pkgspec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"sigs.k8s.io/yaml"
)

// flattenSource resolves a source-only upstream layer. Installed archives contain
// ordinary SFP files: no layer resolution is needed after packing.
func flattenSource(files map[string][]byte) (map[string][]byte, error) {
	upstream, manual := map[string][]byte{}, map[string][]byte{}
	for name, data := range files {
		if strings.HasPrefix(name, "upstream/") {
			upstream[strings.TrimPrefix(name, "upstream/")] = data
		} else {
			manual[name] = data
		}
	}
	if len(upstream) == 0 {
		return files, nil
	}
	for _, layer := range []map[string][]byte{upstream, manual} {
		p := &Package{Files: layer}
		r := Report{}
		for _, name := range sortedFiles(layer) {
			if err := p.decode(name, &r); err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
		}
		if len(r.Errors) > 0 {
			return nil, fmt.Errorf("%s", r.String())
		}
	}
	out := map[string][]byte{}
	for name, data := range upstream {
		out[name] = data
	}
	for name, data := range manual {
		out[name] = data
	}
	for _, group := range []layerGroup{
		{"operations", "operations", "id", "operations/merged", 100},
		{"capabilities", "bindings", "capability", "capabilities", 0},
		{"capabilities", "definitions", "id", "capabilities", 0},
		{"interfaces", "interfaces", "operation", "interfaces", 0},
		{"datasets", "datasets", "id", "datasets", 0},
		{"datasets", "extensions", "key", "datasets", 0},
		{"cases", "cases", "name", "tests/cases/merged", 100},
	} {
		if err := mergeLayerGroup(out, upstream, manual, group); err != nil {
			return nil, err
		}
	}
	r := Report{}
	reader := fileReader{files: map[string][]byte{}, seen: map[string]bool{}, report: &r}
	for _, name := range sortedFiles(out) {
		if err := reader.add(name, int64(len(out[name])), bytes.NewReader(out[name])); err != nil {
			return nil, err
		}
	}
	return out, nil
}

type layerGroup struct {
	kind, field, key, destination string
	chunk                         int
}

func layerEntries(files map[string][]byte, group layerGroup) (map[string]json.RawMessage, error) {
	entries := map[string]json.RawMessage{}
	for _, name := range sortedFiles(files) {
		if fileKind(name) != group.kind {
			continue
		}
		var doc map[string][]json.RawMessage
		raw, err := yaml.YAMLToJSONStrict(files[name])
		if err != nil {
			return nil, err
		}
		if err = json.Unmarshal(raw, &doc); err != nil {
			return nil, err
		}
		for _, entry := range doc[group.field] {
			var obj map[string]any
			if err = json.Unmarshal(entry, &obj); err != nil {
				return nil, err
			}
			id, ok := obj[group.key].(string)
			if !ok || id == "" {
				return nil, fmt.Errorf("%s: missing %s", name, group.key)
			}
			if _, exists := entries[id]; exists {
				return nil, fmt.Errorf("%s: duplicate %s %q within layer", name, group.key, id)
			}
			entries[id] = entry
		}
	}
	return entries, nil
}

func mergeLayerGroup(out, upstream, manual map[string][]byte, group layerGroup) error {
	entries, err := layerEntries(upstream, group)
	if err != nil {
		return err
	}
	overrides, err := layerEntries(manual, group)
	if err != nil {
		return err
	}
	for id, entry := range overrides {
		entries[id] = entry
	}
	if len(entries) == 0 {
		return nil
	}
	rows := make([]json.RawMessage, 0, len(entries))
	keys := map[string][]byte{}
	for id := range entries {
		keys[id] = nil
	}
	for _, id := range sortedFiles(keys) {
		rows = append(rows, entries[id])
	}
	if group.chunk == 0 {
		name := group.destination + ".yaml"
		var doc map[string]any
		if data, ok := out[name]; ok {
			if err := yaml.UnmarshalStrict(data, &doc); err != nil {
				return err
			}
		}
		if doc == nil {
			doc = map[string]any{}
		}
		doc[group.field] = rows
		out[name], err = json.MarshalIndent(doc, "", "  ")
		return err
	}
	for name := range out {
		if fileKind(name) == group.kind {
			delete(out, name)
		}
	}
	for start, part := 0, 1; start < len(rows); part++ {
		end := min(start+group.chunk, len(rows))
		data, err := boundedLayerChunk(group.field, rows, start, &end)
		if err != nil {
			return err
		}
		out[fmt.Sprintf("%s-%03d.yaml", group.destination, part)] = data
		start = end
	}
	return nil
}

func boundedLayerChunk(field string, rows []json.RawMessage, start int, end *int) ([]byte, error) {
	for {
		data, err := json.MarshalIndent(map[string]any{field: rows[start:*end]}, "", "  ")
		if err != nil {
			return nil, err
		}
		if int64(len(data)+1) <= MaxFileBytes {
			return append(data, '\n'), nil
		}
		if *end == start+1 {
			return nil, fmt.Errorf("flattened %s entry exceeds file size limit", field)
		}
		*end = start + (*end-start)/2
	}
}
