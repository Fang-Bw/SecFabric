package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// Values live only for this recording case. Reports and diagnostic logs receive
// a redacted projection after comparison, never a replacement comparison value.
type referenceSession struct {
	mu     sync.Mutex
	values []any
}

func (s *referenceSession) remember(value any) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values = append(s.values, value)
}

func (s *referenceSession) secrets() []any {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]any{}, s.values...)
}

func invokeReferenceSteps(ctx context.Context, c Case, base, upstream string) (any, error) {
	outputs := []any{}
	for _, setup := range c.Reference.Setup {
		input, err := resolveReferenceInput(c, setup.Input, outputs, upstream)
		if err != nil {
			return nil, err
		}
		if c.encodeInput != nil {
			input, err = c.encodeInput(setup.Method, input)
			if err != nil {
				return nil, err
			}
		}
		output, err := callConnect(ctx, base+setup.Method, input)
		if err != nil {
			return nil, fmt.Errorf("reference setup: %w", err)
		}
		outputs = append(outputs, output)
	}
	input, err := resolveReferenceInput(c, c.Reference.Input, outputs, upstream)
	if err != nil {
		return nil, err
	}
	if c.encodeInput != nil {
		input, err = c.encodeInput(c.Reference.Method, input)
		if err != nil {
			return nil, err
		}
	}
	return callConnect(ctx, base+c.Reference.Method, input)
}

func resolveReferenceInput(c Case, input map[string]any, outputs []any, upstream string) (map[string]any, error) {
	resolved, err := resolveSetupValue(input, outputs, c.session)
	if err != nil {
		return nil, err
	}
	result := resolved.(map[string]any)
	if c.Reference.EndpointBindings == nil {
		return referenceInput(result, upstream), nil
	}
	bindings, err := referenceConfig(c.Reference, upstream)
	if err != nil {
		return nil, err
	}
	for field := range c.Reference.EndpointBindings {
		if value, ok := result[field].(string); ok && value == "$upstream" {
			result[field] = bindings[field]
		}
	}
	return result, nil
}

func resolveSetupValue(value any, outputs []any, session *referenceSession) (any, error) {
	switch value := value.(type) {
	case map[string]any:
		if path, exists := value["$setup"]; exists {
			pointer, ok := path.(string)
			if !ok || len(value) != 1 || !validSetupPointer(pointer) {
				return nil, fmt.Errorf("setup reference must be a single JSON pointer into prior outputs")
			}
			selected, ok := atPointer(outputs, pointerParts(pointer))
			if !ok {
				return nil, fmt.Errorf("setup reference does not resolve in this case's prior outputs")
			}
			session.remember(selected)
			return jsonValue(selected)
		}
		result := map[string]any{}
		for key, child := range value {
			resolved, err := resolveSetupValue(child, outputs, session)
			if err != nil {
				return nil, err
			}
			result[key] = resolved
		}
		return result, nil
	case []any:
		result := make([]any, len(value))
		for index, child := range value {
			resolved, err := resolveSetupValue(child, outputs, session)
			if err != nil {
				return nil, err
			}
			result[index] = resolved
		}
		return result, nil
	default:
		return value, nil
	}
}

func validSetupPointer(pointer string) bool {
	if !strings.HasPrefix(pointer, "/") || strings.Contains(pointer, "*") {
		return false
	}
	for index := 0; index < len(pointer); index++ {
		if pointer[index] != '~' {
			continue
		}
		index++
		if index == len(pointer) || (pointer[index] != '0' && pointer[index] != '1') {
			return false
		}
	}
	return true
}
