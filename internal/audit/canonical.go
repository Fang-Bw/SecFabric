package audit

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
)

// This struct's field order is the stable v1 audit encoding. ID is the storage
// sequence, not part of the event. Previous hash is prepended as lowercase hex.
type canonicalEvent struct {
	TS           string          `json:"ts"`
	ActorKind    string          `json:"actorKind"`
	ActorID      int64           `json:"actorId"`
	ActorName    string          `json:"actorName"`
	Action       string          `json:"action"`
	ResourceKind string          `json:"resourceKind"`
	ResourceID   string          `json:"resourceId"`
	Result       string          `json:"result"`
	Detail       json.RawMessage `json:"detail"`
	IP           string          `json:"ip"`
	RequestID    string          `json:"requestId"`
}

func recordHash(row *model.AuditLog) (string, error) {
	detail, err := canonicalDetail([]byte(row.Detail))
	if err != nil {
		return "", err
	}
	encoded, err := json.Marshal(canonicalEvent{
		TS: row.TS.UTC().Format(time.RFC3339Nano), ActorKind: row.ActorKind, ActorID: row.ActorID, ActorName: row.ActorName,
		Action: row.Action, ResourceKind: row.ResourceKind, ResourceID: row.ResourceID, Result: row.Result,
		Detail: detail, IP: row.IP, RequestID: row.RequestID,
	})
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(append([]byte(row.PrevHash), encoded...))
	return hex.EncodeToString(digest[:]), nil
}

func canonicalDetail(raw []byte) ([]byte, error) {
	value, err := decodeDetail(raw)
	if err != nil {
		return nil, err
	}
	normalized, err := normalizeNumbers(value)
	if err != nil {
		return nil, err
	}
	return json.Marshal(normalized)
}

func decodeDetail(raw []byte) (map[string]any, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value map[string]any
	if err := decoder.Decode(&value); err != nil {
		return nil, errors.New("audit detail must be a JSON object")
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return nil, errors.New("audit detail must contain one JSON object")
	}
	if value == nil {
		return nil, errors.New("audit detail must be a JSON object")
	}
	return value, nil
}

func eventDetail(detail map[string]any) ([]byte, error) {
	if detail == nil {
		detail = map[string]any{}
	}
	raw, err := json.Marshal(detail)
	if err != nil {
		return nil, errors.New("audit detail must contain valid JSON values")
	}
	value, err := decodeDetail(raw)
	if err != nil {
		return nil, err
	}
	return json.Marshal(redact(value))
}

// Callers provide safe metadata; this additional boundary strips common secret
// fields even when they occur inside nested structs, maps or arrays.
func redact(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			if sensitiveKey(key) {
				typed[key] = "[REDACTED]"
				continue
			}
			typed[key] = redact(child)
		}
	case []any:
		for index, child := range typed {
			typed[index] = redact(child)
		}
	}
	return value
}

func sensitiveKey(key string) bool {
	normalized := strings.ToLower(strings.NewReplacer("_", "", "-", "", ".", "").Replace(key))
	if strings.Contains(normalized, "secret") || strings.Contains(normalized, "password") {
		return true
	}
	switch normalized {
	case "token", "accesstoken", "refreshtoken", "sessiontoken", "apitoken", "authorization", "cookie", "credentials":
		return true
	default:
		return false
	}
}
