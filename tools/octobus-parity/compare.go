package main

import (
	"encoding/json"
	"fmt"
	"math/big"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

type Mask struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}
type Difference struct {
	Path      string `json:"path"`
	Reference any    `json:"reference"`
	SFP       any    `json:"sfp"`
	Kind      string `json:"kind"`
}

func compare(reference, sfp any, masks []Mask) ([]Difference, error) {
	for _, mask := range masks {
		if !strings.HasPrefix(mask.Path, "/") || strings.TrimSpace(mask.Reason) == "" {
			return nil, fmt.Errorf("mask requires an absolute JSON pointer and a reason")
		}
		if err := validateMask(reference, sfp, mask); err != nil {
			return nil, err
		}
	}
	diffs := []Difference{}
	walkDifferences("", reference, sfp, true, true, masks, &diffs)
	return diffs, nil
}

func validateMask(left, right any, mask Mask) error {
	parts := strings.Split(strings.TrimPrefix(mask.Path, "/"), "/")
	a, err := maskTargets(left, parts)
	if err != nil {
		return err
	}
	b, err := maskTargets(right, parts)
	if err != nil {
		return err
	}
	if a+b == 0 {
		return fmt.Errorf("mask %s matches no field", mask.Path)
	}
	return nil
}

func maskTargets(value any, parts []string) (int, error) {
	if len(parts) == 0 {
		switch value.(type) {
		case map[string]any, []any:
			return 0, fmt.Errorf("masks may only match scalar leaves")
		}
		return 1, nil
	}
	count := 0
	for key, child := range children(value) {
		if parts[0] != "*" && parts[0] != escapePointer(key) {
			continue
		}
		n, err := maskTargets(child, parts[1:])
		if err != nil {
			return 0, err
		}
		count += n
	}
	return count, nil
}

func children(value any) map[string]any {
	switch value := value.(type) {
	case map[string]any:
		return value
	case []any:
		out := map[string]any{}
		for i, child := range value {
			out[strconv.Itoa(i)] = child
		}
		return out
	}
	return nil
}

func walkDifferences(path string, left, right any, leftOK, rightOK bool, masks []Mask, out *[]Difference) {
	if !leftOK || !rightOK {
		*out = append(*out, Difference{path, left, right, "missing"})
		return
	}
	if reflect.TypeOf(left) != reflect.TypeOf(right) {
		*out = append(*out, Difference{path, left, right, "type"})
		return
	}
	a, b := children(left), children(right)
	if a != nil || b != nil {
		walkChildren(path, a, b, masks, out)
		return
	}
	if equalScalar(left, right) || masked(path, masks) {
		return
	}
	*out = append(*out, Difference{path, left, right, "value"})
}

func equalScalar(left, right any) bool {
	a, aOK := left.(json.Number)
	b, bOK := right.(json.Number)
	if aOK && bOK {
		x, xOK := new(big.Rat).SetString(string(a))
		y, yOK := new(big.Rat).SetString(string(b))
		return xOK && yOK && x.Cmp(y) == 0
	}
	return reflect.DeepEqual(left, right)
}

func walkChildren(path string, left, right map[string]any, masks []Mask, out *[]Difference) {
	keys := map[string]bool{}
	for key := range left {
		keys[key] = true
	}
	for key := range right {
		keys[key] = true
	}
	ordered := make([]string, 0, len(keys))
	for key := range keys {
		ordered = append(ordered, key)
	}
	sort.Strings(ordered)
	for _, key := range ordered {
		a, aOK := left[key]
		b, bOK := right[key]
		walkDifferences(path+"/"+escapePointer(key), a, b, aOK, bOK, masks, out)
	}
}

func masked(path string, masks []Mask) bool {
	parts := strings.Split(path, "/")
	for _, mask := range masks {
		if matchParts(parts, strings.Split(mask.Path, "/")) {
			return true
		}
	}
	return false
}

func matchParts(path, pattern []string) bool {
	if len(path) != len(pattern) {
		return false
	}
	for i, segment := range pattern {
		if segment != "*" && segment != path[i] {
			return false
		}
	}
	return true
}

func escapePointer(key string) string {
	return strings.ReplaceAll(strings.ReplaceAll(key, "~", "~0"), "/", "~1")
}
