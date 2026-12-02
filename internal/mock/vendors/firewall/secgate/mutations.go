package secgate

import (
	"encoding/json"
	"net/http"
)

func (s *server) changeBlacklist(w http.ResponseWriter, entry rpcEntry) {
	var in struct {
		Config struct {
			Items []map[string]any `json:"blacklist_cp"`
		} `json:"addr_blacklist_cp"`
	}
	if json.Unmarshal(entry.Body, &in) != nil || len(in.Config.Items) != 1 {
		send(w, 200, map[string]any{"head": head(2, "one target required")})
		return
	}
	row := in.Config.Items[0]
	start, ok := row["ip_start"].(string)
	end, valid := row["ip_end"].(string)
	if !ok || !valid || start == "" || end == "" {
		send(w, 200, map[string]any{"head": head(2, "address required")})
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry.Head.Function == "add_blacklist_ip" {
		s.rows = append(s.rows, row)
	} else {
		kept := []map[string]any{}
		for _, existing := range s.rows {
			if existing["ip_start"] != start || existing["ip_end"] != end {
				kept = append(kept, existing)
			}
		}
		s.rows = kept
	}
	send(w, 200, map[string]any{"head": head(0, "ok")})
}
