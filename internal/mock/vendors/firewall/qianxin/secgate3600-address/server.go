// Package mockvendor models SecGate3600 interface families with synthetic state.
package mockvendor

import (
	"encoding/json"
	"net/http"
	"sync"
)

func New(_ int64, credential string) http.Handler { return Family("address", credential) }

// Family deliberately keeps arbitrary writes unbound at the package layer.
func Family(family, credential string) http.Handler {
	var mu sync.Mutex
	state := map[string][]any{"sec_policy": {}, "obj_addr": {}}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if family == "http-x" {
			httpX(w, r, credential)
			return
		}
		if r.Method != "POST" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if r.URL.Path == "/v1.0/login" {
			login(w, r, credential)
			return
		}
		c, err := r.Cookie("token")
		if err != nil || c.Value != "fake-b2-session" {
			http.Error(w, "unauthorized", 401)
			return
		}
		switch r.URL.Path {
		case "/v1.0/out":
			respond(w, map[string]any{"success": true})
		case "/v1.0/rest/":
			rest(w, r, family, state)
		default:
			http.NotFound(w, r)
		}
	})
}
func login(w http.ResponseWriter, r *http.Request, credential string) {
	var v struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&v) != nil || v.Username != "demo" || v.Password != credential {
		http.Error(w, "unauthorized", 401)
		return
	}
	respond(w, map[string]any{"success": true, "result": map[string]any{"error_code": "success", "token": "fake-b2-session"}})
}
func rest(w http.ResponseWriter, r *http.Request, family string, state map[string][]any) {
	var v []struct {
		Head struct {
			Module   string `json:"module"`
			Function string `json:"function"`
		} `json:"head"`
		Body map[string]any `json:"body"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&v) != nil || len(v) != 1 {
		http.Error(w, "invalid envelope", 400)
		return
	}
	h := v[0].Head
	if family == "address" && h.Module == "obj_address" && h.Function == "set_obj_addr_conf" {
		state["obj_addr"], _ = v[0].Body["obj_addr"].([]any)
		respond(w, map[string]any{"head": map[string]any{"error_code": 0}, "body": map[string]any{}})
		return
	}
	if family != "policy" || h.Module != "sec_policy" {
		http.NotFound(w, r)
		return
	}
	switch h.Function {
	case "get_sec_policy":
		respond(w, map[string]any{"head": map[string]any{"error_code": 0}, "body": map[string]any{"sec_policy": state["sec_policy"]}})
	case "set_sec_policy":
		state["sec_policy"], _ = v[0].Body["sec_policy"].([]any)
		respond(w, map[string]any{"head": map[string]any{"error_code": 0}, "body": map[string]any{}})
	case "set_move_sec_policy_pri":
		respond(w, map[string]any{"head": map[string]any{"error_code": 0}, "body": map[string]any{}})
	default:
		http.NotFound(w, r)
	}
}
func httpX(w http.ResponseWriter, r *http.Request, credential string) {
	if r.URL.Path == "/webui/login/auth" && r.Method == "GET" {
		if r.URL.Query().Get("user") != "demo" || r.URL.Query().Get("password") != credential {
			http.Error(w, "unauthorized", 401)
			return
		}
		respond(w, map[string]any{"uuid": "fake-b2-session"})
		return
	}
	if r.URL.Path != "/webui/blacklist/set" || r.Method != "POST" {
		http.NotFound(w, r)
		return
	}
	if r.URL.Query().Get("uuid") != "fake-b2-session" {
		http.Error(w, "unauthorized", 401)
		return
	}
	var v map[string]any
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&v) != nil || v["ip"] == nil || v["mask"] != "255.255.255.255" {
		http.Error(w, "invalid host", 400)
		return
	}
	respond(w, map[string]any{"success": true})
}
func respond(w http.ResponseWriter, v any) {
	if err := json.NewEncoder(w).Encode(v); err != nil {
		return
	}
}
