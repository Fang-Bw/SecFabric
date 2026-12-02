package logic

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/JimWen/secfabric/internal/app/restful/internal/types"
	"github.com/JimWen/secfabric/internal/auth"
)

// convert maps safe domain DTOs to the DSL-generated wire contract. JSON tags
// preserve nullable timestamps and the intentionally hidden credential fields.
func convert[T any](value any, err error) (*T, error) {
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, auth.SafeError(err)
	}
	var result T
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, auth.SafeError(err)
	}
	return &result, nil
}
func items[T any](values []T, err error) (map[string]any, error) {
	if values == nil {
		values = []T{}
	}
	return map[string]any{"items": values}, err
}
func success(err error) (*types.Success, error) {
	if err != nil {
		return nil, err
	}
	return &types.Success{Ok: true}, nil
}
func timestamp(raw string) (*time.Time, error) {
	if raw == "" {
		return nil, nil
	}
	value, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return nil, auth.Invalid("Timestamp must use RFC3339 format")
	}
	value = value.UTC()
	return &value, nil
}
func actorID(raw string) (*int64, error) {
	if raw == "" {
		return nil, nil
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value < 0 {
		return nil, auth.Invalid("actorId must be a nonnegative integer")
	}
	return &value, nil
}

func deviceLabels(raw string) (map[string]string, error) {
	result := map[string]string{}
	if raw == "" {
		return result, nil
	}
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return nil, auth.Invalid("Labels must be a JSON object of string values")
	}
	return result, nil
}
