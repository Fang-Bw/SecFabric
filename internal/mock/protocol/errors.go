package protocol

import (
	"encoding/json"
	"net/http"
)

// Error emits a stable JSON error without echoing credentials or request data.
func Error(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
