// Package schema provides offline draft-2020-12 validation for SFP schemas.
package schema

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	js "github.com/santhosh-tekuri/jsonschema/v6"
	"net/netip"
	"sync"
	"time"
)

const compiledCacheLimit = 2048

var compiledCache = struct {
	sync.RWMutex
	schemas map[[32]byte]*js.Schema
}{schemas: map[[32]byte]*js.Schema{}}

type offline struct{}

func (offline) Load(string) (any, error) {
	return nil, fmt.Errorf("external schema references are forbidden")
}
func Compile(doc any) (*js.Schema, error) {
	var key [32]byte
	cacheable := false
	if raw, err := json.Marshal(doc); err == nil {
		key = sha256.Sum256(raw)
		cacheable = true
		compiledCache.RLock()
		cached := compiledCache.schemas[key]
		compiledCache.RUnlock()
		if cached != nil {
			return cached, nil
		}
	}
	compiled, err := compileUncached(doc)
	if err != nil || !cacheable {
		return compiled, err
	}
	compiledCache.Lock()
	if existing := compiledCache.schemas[key]; existing != nil {
		compiledCache.Unlock()
		return existing, nil
	}
	if len(compiledCache.schemas) >= compiledCacheLimit {
		clear(compiledCache.schemas)
	}
	compiledCache.schemas[key] = compiled
	compiledCache.Unlock()
	return compiled, nil
}

func compileUncached(doc any) (*js.Schema, error) {
	c := js.NewCompiler()
	c.DefaultDraft(js.Draft2020)
	c.UseLoader(offline{})
	c.AssertFormat()
	c.RegisterFormat(&js.Format{Name: "sf-ip-or-cidr", Validate: func(v any) error {
		s, ok := v.(string)
		if !ok {
			return nil
		}
		if _, err := netip.ParseAddr(s); err == nil {
			return nil
		}
		_, err := netip.ParsePrefix(s)
		return err
	}})
	c.RegisterFormat(&js.Format{Name: "sf-duration", Validate: func(v any) error {
		s, ok := v.(string)
		if !ok {
			return nil
		}
		d, err := time.ParseDuration(s)
		if err != nil {
			return err
		}
		if d <= 0 {
			return fmt.Errorf("duration must be positive")
		}
		return nil
	}})
	if err := c.AddResource("https://secfabric.invalid/schema", doc); err != nil {
		return nil, err
	}
	return c.Compile("https://secfabric.invalid/schema")
}

// Defaults copies a JSON input and applies property/item defaults, local
// references and allOf. Branch-dependent defaults are intentionally not guessed.
func Defaults(doc map[string]any, input any) (any, error) {
	compiled, err := Compile(doc)
	if err != nil {
		return nil, err
	}
	out, err := clone(input)
	if err != nil {
		return nil, err
	}
	if err = apply(compiled, out, 0); err != nil {
		return nil, err
	}
	return out, nil
}
func clone(v any) (any, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var copy any
	err = json.Unmarshal(b, &copy)
	return copy, err
}
func apply(s *js.Schema, v any, depth int) error {
	if s == nil || v == nil {
		return nil
	}
	if depth > 64 {
		return fmt.Errorf("schema default recursion exceeds 64 levels")
	}
	if err := apply(s.Ref, v, depth+1); err != nil {
		return err
	}
	for _, branch := range s.AllOf {
		if err := apply(branch, v, depth+1); err != nil {
			return err
		}
	}
	switch value := v.(type) {
	case map[string]any:
		return objectDefaults(s, value, depth)
	case []any:
		return arrayDefaults(s, value, depth)
	}
	return nil
}
func objectDefaults(s *js.Schema, values map[string]any, depth int) error {
	for key, property := range s.Properties {
		if err := insertDefault(property, key, values); err != nil {
			return err
		}
		if err := apply(property, values[key], depth+1); err != nil {
			return err
		}
	}
	return nil
}
func insertDefault(s *js.Schema, key string, values map[string]any) error {
	if _, exists := values[key]; exists {
		return nil
	}
	seen := map[*js.Schema]bool{}
	for s != nil && !seen[s] {
		seen[s] = true
		if s.Default == nil {
			s = s.Ref
			continue
		}
		copy, err := clone(*s.Default)
		if err != nil {
			return err
		}
		values[key] = copy
		return nil
	}
	return nil
}
func arrayDefaults(s *js.Schema, values []any, depth int) error {
	for i, v := range values {
		item := s.Items2020
		if i < len(s.PrefixItems) {
			item = s.PrefixItems[i]
		}
		if err := apply(item, v, depth+1); err != nil {
			return err
		}
	}
	return nil
}
