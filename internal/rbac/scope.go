package rbac

import (
	"encoding/json"
	"errors"
	"io"
	"sort"
	"strings"
)

type Selector struct {
	Labels map[string][]string `json:"labels"`
}
type Scope struct {
	All       bool       `json:"all"`
	Selectors []Selector `json:"selectors"`
}

// ParseSelector accepts only the documented labels/in selector. Nil represents
// unrestricted access; an empty union of bindings represents no access.
func ParseSelector(raw string) (*Selector, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	if err := checkJSONKeys(json.NewDecoder(strings.NewReader(raw))); err != nil {
		return nil, errors.New("scope must contain valid JSON with unique object keys")
	}
	var fields map[string]json.RawMessage
	decoder := json.NewDecoder(strings.NewReader(raw))
	if err := decoder.Decode(&fields); err != nil {
		return nil, errors.New("scope must be a labels selector with string arrays")
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return nil, errors.New("scope must contain one JSON value")
	}
	for key := range fields {
		if key != "labels" {
			return nil, errors.New("scope only supports the exact field name labels")
		}
	}
	selector := Selector{}
	if labels, exists := fields["labels"]; exists {
		if err := json.Unmarshal(labels, &selector.Labels); err != nil {
			return nil, errors.New("scope labels must map to string arrays")
		}
	}
	if len(selector.Labels) == 0 {
		return nil, nil
	}
	if err := validateSelector(selector); err != nil {
		return nil, err
	}
	copy := cloneSelector(selector)
	return &copy, nil
}

func checkJSONKeys(decoder *json.Decoder) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	if token == json.Delim('{') {
		return checkObjectKeys(decoder)
	}
	if token != json.Delim('[') {
		return nil
	}
	for decoder.More() {
		if err := checkJSONKeys(decoder); err != nil {
			return err
		}
	}
	_, err = decoder.Token()
	return err
}

func checkObjectKeys(decoder *json.Decoder) error {
	seen := make(map[string]bool)
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return err
		}
		key, ok := token.(string)
		if !ok || seen[key] {
			return errors.New("duplicate or invalid object key")
		}
		seen[key] = true
		if err := checkJSONKeys(decoder); err != nil {
			return err
		}
	}
	_, err := decoder.Token()
	return err
}

func validateSelector(selector Selector) error {
	for key, values := range selector.Labels {
		if strings.TrimSpace(key) == "" || len(values) == 0 {
			return errors.New("scope label keys and value arrays must not be empty")
		}
		for _, value := range values {
			if strings.TrimSpace(value) == "" {
				return errors.New("scope label values must not be empty")
			}
		}
	}
	return nil
}

func cloneSelector(selector Selector) Selector {
	result := Selector{Labels: make(map[string][]string, len(selector.Labels))}
	for key, values := range selector.Labels {
		result.Labels[key] = NewPermissionSet(values...).List()
	}
	return result
}

func UnionScopes(selectors ...*Selector) Scope {
	result := Scope{Selectors: []Selector{}}
	for _, selector := range selectors {
		if selector == nil || len(selector.Labels) == 0 {
			return Scope{All: true, Selectors: []Selector{}}
		}
		result.Selectors = append(result.Selectors, cloneSelector(*selector))
	}
	return result
}

// Intersect narrows each alternative binding with an optional token selector.
func (s Scope) Intersect(selector *Selector) Scope {
	if selector == nil || len(selector.Labels) == 0 {
		return s
	}
	if s.All {
		return UnionScopes(selector)
	}
	result := Scope{Selectors: []Selector{}}
	for _, alternative := range s.Selectors {
		if merged, ok := intersectSelectors(alternative, *selector); ok {
			result.Selectors = append(result.Selectors, merged)
		}
	}
	return result
}

func intersectSelectors(left, right Selector) (Selector, bool) {
	result := cloneSelector(left)
	for key, values := range right.Labels {
		previous, exists := result.Labels[key]
		if !exists {
			result.Labels[key] = append([]string(nil), values...)
			continue
		}
		common := NewPermissionSet(previous...).Intersect(NewPermissionSet(values...)).List()
		if len(common) == 0 {
			return Selector{}, false
		}
		result.Labels[key] = common
	}
	return result, true
}

func (s Scope) Matches(labels map[string]string) bool {
	if s.All {
		return true
	}
	for _, selector := range s.Selectors {
		if selectorMatches(selector, labels) {
			return true
		}
	}
	return false
}

// Contains reports whether every device matching selector is guaranteed to match
// this scope (including across a union of multiple bindings while preserving
// cross-label-key correlations). A nil or empty selector represents unrestricted access.
func (s Scope) Contains(selector *Selector) bool {
	if s.All {
		return true
	}
	if selector == nil || len(selector.Labels) == 0 {
		return false
	}
	candidates := make([]Selector, 0, len(s.Selectors))
	for _, allowed := range s.Selectors {
		if selectorContains(allowed, *selector) {
			return true
		}
		if selectorKeysSubset(allowed, *selector) {
			candidates = append(candidates, allowed)
		}
	}
	if len(candidates) == 0 {
		return false
	}
	budget := 1024
	return coveredByUnion(candidates, *selector, &budget)
}

func selectorKeysSubset(outer, inner Selector) bool {
	for key := range outer.Labels {
		if len(inner.Labels[key]) == 0 {
			return false
		}
	}
	return true
}

func coveredByUnion(candidates []Selector, current Selector, budget *int) bool {
	if *budget <= 0 {
		return false
	}
	*budget--
	for _, cand := range candidates {
		if selectorContains(cand, current) {
			return true
		}
	}
	splitKey := ""
	for key, values := range current.Labels {
		if len(values) <= 1 {
			continue
		}
		for _, cand := range candidates {
			if _, used := cand.Labels[key]; used {
				if splitKey == "" || key < splitKey {
					splitKey = key
				}
				break
			}
		}
	}
	if splitKey == "" {
		return false
	}
	for _, val := range current.Labels[splitKey] {
		next := Selector{Labels: make(map[string][]string, len(current.Labels))}
		for k, vs := range current.Labels {
			next.Labels[k] = vs
		}
		next.Labels[splitKey] = []string{val}
		if !coveredByUnion(candidates, next, budget) {
			return false
		}
	}
	return true
}

func selectorContains(outer, inner Selector) bool {
	for key, outerValues := range outer.Labels {
		innerValues, exists := inner.Labels[key]
		if !exists || len(innerValues) == 0 {
			return false
		}
		allowed := NewPermissionSet(outerValues...)
		if !allowed.ContainsAll(NewPermissionSet(innerValues...)) {
			return false
		}
	}
	return true
}

func selectorMatches(selector Selector, labels map[string]string) bool {
	for key, allowed := range selector.Labels {
		value, exists := labels[key]
		if !exists {
			return false
		}
		ordered := append([]string(nil), allowed...)
		sort.Strings(ordered)
		index := sort.SearchStrings(ordered, value)
		if index == len(ordered) || ordered[index] != value {
			return false
		}
	}
	return true
}
