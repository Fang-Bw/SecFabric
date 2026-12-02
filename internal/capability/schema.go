package capability

import (
	"bytes"
	"encoding/json"
)

// Preserve dictionary property declaration order across Go map serialization.
// JSON Schema validation ignores this UI-only annotation.
func schemaWithOrder(data json.RawMessage) (map[string]any, error) {
	var schema map[string]any
	if err := json.Unmarshal(data, &schema); err != nil {
		return nil, err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	if properties, ok := raw["properties"]; ok {
		ordered, fields, err := orderedProperties(properties)
		if err != nil {
			return nil, err
		}
		schema["properties"], schema["x-sf-order"] = fields, ordered
	}
	if item, ok := raw["items"]; ok {
		child, err := childSchemaWithOrder(item)
		if err != nil {
			return nil, err
		}
		schema["items"] = child
	}
	return schema, nil
}
func orderedProperties(data json.RawMessage) ([]string, map[string]any, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	if _, err := decoder.Token(); err != nil {
		return nil, nil, err
	}
	order := []string{}
	fields := map[string]any{}
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return nil, nil, err
		}
		var raw json.RawMessage
		if err = decoder.Decode(&raw); err != nil {
			return nil, nil, err
		}
		field, err := childSchemaWithOrder(raw)
		if err != nil {
			return nil, nil, err
		}
		name := key.(string)
		order = append(order, name)
		fields[name] = field
	}
	return order, fields, nil
}
func (d *Definition) UnmarshalJSON(data []byte) error {
	type plain Definition
	var value plain
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	var schemas struct{ Input, Output json.RawMessage }
	if err := json.Unmarshal(data, &schemas); err != nil {
		return err
	}
	var err error
	// Wire schemas already carry declaration order; do not replace it with
	// alphabetic property order from a serialized Go map.
	if _, ok := value.Input["x-sf-order"]; !ok {
		value.Input, err = schemaWithOrder(schemas.Input)
		if err != nil {
			return err
		}
	}
	if _, ok := value.Output["x-sf-order"]; !ok {
		value.Output, err = schemaWithOrder(schemas.Output)
		if err != nil {
			return err
		}
	}
	*d = Definition(value)
	return nil
}

// Nested JSON Schemas may be boolean; preserve those values while annotating
// object schemas for the capability UI.
func childSchemaWithOrder(data json.RawMessage) (any, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '{' {
		return schemaWithOrder(data)
	}
	var value any
	err := json.Unmarshal(data, &value)
	return value, err
}
