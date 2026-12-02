package mockvendor

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/JimWen/secfabric/internal/mock/vendors/b4assetid"
)

//go:embed fixture.json
var fixture []byte

// New serves independently authored synthetic protocol fixtures.
func New(seed int64, credential string) http.Handler {
	upstream := b4assetid.New(fixture, credential)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/" && r.Header.Get("X-TC-Action") == "SearchSession" {
			if !validSessionRequest(r) {
				http.Error(w, "SearchSession requires Id or StartTime and Kind (1-4)", http.StatusBadRequest)
				return
			}
		}
		upstream.ServeHTTP(w, r)
	})
}

// SC-S16 defines two search modes; Filters is not a SearchSession parameter.
func validSessionRequest(r *http.Request) bool {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return false
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))
	var body map[string]any
	if json.Unmarshal(raw, &body) != nil || body == nil {
		return false
	}
	if _, exists := body["Filters"]; exists {
		return false
	}
	if id, ok := body["Id"].(string); ok && id != "" {
		return true
	}
	start, _ := body["StartTime"].(string)
	if _, err := time.Parse(time.RFC3339Nano, start); err != nil {
		return false
	}
	kind, _ := body["Kind"].(float64)
	if kind != 1 && kind != 2 && kind != 3 && kind != 4 {
		return false
	}
	if end, exists := body["EndTime"]; exists {
		value, ok := end.(string)
		if !ok {
			return false
		}
		_, err := time.Parse(time.RFC3339Nano, value)
		return err == nil
	}
	return true
}
