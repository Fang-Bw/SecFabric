package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func pointerParts(path string) []string {
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	for i, s := range parts {
		parts[i] = strings.ReplaceAll(strings.ReplaceAll(s, "~1", "/"), "~0", "~")
	}
	return parts
}
func childAt(value any, key string) (any, bool) {
	switch v := value.(type) {
	case map[string]any:
		x, ok := v[key]
		return x, ok
	case []any:
		i, err := strconv.Atoi(key)
		if err == nil && i >= 0 && i < len(v) {
			return v[i], true
		}
	}
	return nil, false
}
func putChild(value any, key string, child any) bool {
	switch v := value.(type) {
	case map[string]any:
		v[key] = child
		return true
	case []any:
		i, err := strconv.Atoi(key)
		if err == nil && i >= 0 && i < len(v) {
			v[i] = child
			return true
		}
	}
	return false
}
func atPointer(root any, parts []string) (any, bool) {
	value := root
	for _, key := range parts {
		next, ok := childAt(value, key)
		if !ok {
			return nil, false
		}
		value = next
	}
	return value, true
}

// Output paths only relocate object members; arrays are opaque, ordered values.
// Empty ancestors may disappear, but unknown siblings must remain comparable.
func removePointer(root any, parts []string) error {
	if list, ok := root.([]any); ok {
		index, err := strconv.Atoi(parts[0])
		if err != nil || index < 0 || index >= len(list) || len(parts) == 1 {
			return fmt.Errorf("output-map may not rearrange array elements")
		}
		return removePointer(list[index], parts[1:])
	}
	obj, ok := root.(map[string]any)
	if !ok {
		return fmt.Errorf("output-map source parent must be an object")
	}
	key := parts[0]
	if len(parts) == 1 {
		delete(obj, key)
		return nil
	}
	child, ok := obj[key]
	if !ok {
		return nil
	}
	if err := removePointer(child, parts[1:]); err != nil {
		return err
	}
	if m, ok := child.(map[string]any); ok && len(m) == 0 {
		delete(obj, key)
	}
	return nil
}
func insertPointer(root any, parts []string, value any) error {
	if list, ok := root.([]any); ok {
		index, err := strconv.Atoi(parts[0])
		if err != nil || index < 0 || index >= len(list) || len(parts) == 1 {
			return fmt.Errorf("output-map may not rearrange array elements")
		}
		return insertPointer(list[index], parts[1:], value)
	}
	obj, ok := root.(map[string]any)
	if !ok {
		return fmt.Errorf("output-map target parent must be an object")
	}
	key := parts[0]
	if len(parts) == 1 {
		if existing, exists := obj[key]; exists {
			// Mapping a wrapped object up merges its remaining envelope siblings;
			// none may be discarded or overwritten, even by equal values.
			a, aok := existing.(map[string]any)
			b, bok := value.(map[string]any)
			if !aok || !bok {
				return fmt.Errorf("output-map target collision")
			}
			for k := range b {
				if _, exists := a[k]; exists {
					return fmt.Errorf("output-map target collision")
				}
			}
			for k, v := range b {
				a[k] = v
			}
			return nil
		}
		obj[key] = value
		return nil
	}
	child, ok := obj[key]
	if !ok {
		child = map[string]any{}
		obj[key] = child
	}
	return insertPointer(child, parts[1:], value)
}
func moveOutput(root any, from, to string) (bool, error) {
	if strings.Contains(from, "*") {
		return moveOutputPattern(root, root, pointerParts(from), pointerParts(to), nil)
	}
	parts := pointerParts(from)
	value, ok := atPointer(root, parts)
	if !ok {
		return false, nil
	}
	if err := removePointer(root, parts); err != nil {
		return false, err
	}
	return true, insertPointer(root, pointerParts(to), value)
}

func validateOutputPointers(from, to string) error {
	a, b := pointerParts(from), pointerParts(to)
	for _, parts := range [][]string{a, b} {
		for i, part := range parts {
			_, numeric := strconv.Atoi(part)
			if part != "*" && numeric != nil {
				continue
			}
			if i == len(a)-1 || i == len(b)-1 || i >= len(a) || i >= len(b) || !slices.Equal(a[:i+1], b[:i+1]) {
				return fmt.Errorf("array field maps must retain their array path and index")
			}
		}
	}
	return nil
}
func moveOutputPattern(root, node any, from, to, prefix []string) (bool, error) {
	if len(from) == 0 {
		return false, nil
	}
	if from[0] == "*" {
		values, ok := node.([]any)
		if !ok {
			return false, fmt.Errorf("output-map wildcard must select an array")
		}
		changed := false
		for i, value := range values {
			index := strconv.Itoa(i)
			did, err := moveOutputPattern(root, value, from[1:], to[1:], append(append([]string{}, prefix...), index))
			if err != nil {
				return false, err
			}
			changed = changed || did
		}
		return changed, nil
	}
	if !strings.Contains(strings.Join(from, "/"), "*") {
		src := append(append([]string{}, prefix...), from...)
		dst := append(append([]string{}, prefix...), to...)
		return moveOutput(root, joinPointer(src), joinPointer(dst))
	}
	child, ok := childAt(node, from[0])
	if !ok {
		return false, nil
	}
	return moveOutputPattern(root, child, from[1:], to[1:], append(append([]string{}, prefix...), from[0]))
}
func joinPointer(parts []string) string {
	escaped := make([]string, len(parts))
	for i, part := range parts {
		escaped[i] = escapePointer(part)
	}
	return "/" + strings.Join(escaped, "/")
}
