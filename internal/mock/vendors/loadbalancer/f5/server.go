// Package f5 provides independently authored, strict iControl REST fixtures.
package f5

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
)

type server struct {
	password    string
	gtm         bool
	collections map[string][]map[string]any
}

// New creates a simulator with LTM and GTM available; it opens no sockets.
func New(seed int64, credential string) http.Handler { return NewWithGTM(seed, credential, true) }

// NewWithGTM also models a deployment whose GTM endpoints are unavailable.
// Its 404 is a synthetic endpoint-absence case, not a vendor license error claim.
func NewWithGTM(_ int64, credential string, available bool) http.Handler {
	return &server{password: credential, gtm: available, collections: collections()}
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/mgmt/shared/authn/login" {
		s.login(w, r)
		return
	}
	if len(r.Header.Values("X-F5-Auth-Token")) != 1 || r.Header.Get("X-F5-Auth-Token") != "fake-r20-f5-token" || r.Header.Get("Authorization") != "" {
		reply(w, 401, map[string]any{"code": 401, "message": "synthetic authentication required"})
		return
	}
	rows, ok := s.collections[r.URL.Path]
	if !ok {
		reply(w, 404, map[string]any{"code": 404})
		return
	}
	if r.Method != http.MethodGet {
		reply(w, 405, map[string]any{"code": 405})
		return
	}
	expected := map[string][]string{}
	if r.URL.Path == "/mgmt/tm/ltm/pool" || strings.HasPrefix(r.URL.Path, "/mgmt/tm/gtm/pool/") || r.URL.Path == "/mgmt/tm/gtm/server" {
		expected["expandSubcollections"] = []string{"true"}
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 2))
	if err != nil || len(body) != 0 || !reflect.DeepEqual(map[string][]string(r.URL.Query()), expected) {
		reply(w, 400, map[string]any{"code": 400, "message": "synthetic request contract mismatch"})
		return
	}
	if !s.gtm && strings.HasPrefix(r.URL.Path, "/mgmt/tm/gtm/") {
		reply(w, 404, map[string]any{"code": 404, "message": "synthetic GTM endpoint unavailable"})
		return
	}
	reply(w, 200, map[string]any{"items": rows})
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		reply(w, 405, map[string]any{"code": 405})
		return
	}
	if r.URL.RawQuery != "" || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Authorization") != "" || r.Header.Get("X-F5-Auth-Token") != "" {
		reply(w, 400, map[string]any{"code": 400})
		return
	}
	var body map[string]any
	decoder := json.NewDecoder(io.LimitReader(r.Body, 4096))
	expected := map[string]any{"username": "demo", "password": s.password, "loginProviderName": "tmos"}
	if decoder.Decode(&body) != nil || decoder.Decode(new(any)) != io.EOF || !reflect.DeepEqual(body, expected) {
		reply(w, 401, map[string]any{"code": 401, "message": "synthetic credentials rejected"})
		return
	}
	reply(w, 200, map[string]any{"token": map[string]any{"token": "fake-r20-f5-token"}})
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
