package secgate

import (
	"encoding/json"
	"net/http"
)

// The unbound policy replacement retains synthetic state for subsequent reads.
// Other administrative primitives validate their request envelopes only.
func (s *server) administrativeRequest(w http.ResponseWriter, entry rpcEntry) {
	key := "sec_policy"
	if entry.Head.Module == "obj_address" {
		key = "obj_addr"
	}
	var body map[string][]map[string]any
	if json.Unmarshal(entry.Body, &body) != nil || len(body[key]) == 0 {
		send(w, 400, map[string]any{"head": head(2, "nonempty object list required")})
		return
	}
	for _, row := range body[key] {
		if name, ok := row["name"].(string); !ok || name == "" {
			send(w, 400, map[string]any{"head": head(2, "object name required")})
			return
		}
	}
	if entry.Head.Module == "sec_policy" && entry.Head.Function == "set_sec_policy" {
		s.mu.Lock()
		s.policyRows = body[key]
		s.mu.Unlock()
	}
	send(w, 200, map[string]any{"head": head(0, "ok")})
}
