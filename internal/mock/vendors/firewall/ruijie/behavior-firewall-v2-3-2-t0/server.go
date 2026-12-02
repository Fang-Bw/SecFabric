// Package mockvendor verifies native Ruijie signed requests against empty state.
package mockvendor

import (
	"crypto/hmac"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type server struct {
	mu         sync.Mutex
	credential string
	objects    map[string]map[string]map[string]any
}

func New(_ int64, credential string) http.Handler {
	return &server{credential: credential, objects: map[string]map[string]map[string]any{}}
}

func reply(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	code := 0
	if status != 200 {
		code = status
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"code": code, "data": data})
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Method != "POST" || (r.URL.Path != "/api.php/inter/Inter" && r.URL.Path != "/api_reporter.php/inter/Inter") {
		http.NotFound(w, r)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		reply(w, 400, nil)
		return
	}
	stamp := r.Header.Get("HY_BZ_API_TIMESTAMP")
	if _, err = strconv.ParseInt(stamp, 10, 64); err != nil {
		reply(w, 401, nil)
		return
	}
	mac := hmac.New(md5.New, []byte(s.credential))
	_, _ = mac.Write(body)
	_, _ = mac.Write([]byte(stamp))
	expected := hex.EncodeToString(mac.Sum(nil))
	if r.Header.Get("HY_BZ_API_APP_ID") == "" || !hmac.Equal([]byte(expected), []byte(r.Header.Get("HY_BZ_API_SIGNATURE"))) {
		reply(w, 401, nil)
		return
	}
	var payload map[string]any
	if json.Unmarshal(body, &payload) != nil {
		reply(w, 400, nil)
		return
	}
	opt := r.URL.Query().Get("opt")
	if r.URL.Path == "/api_reporter.php/inter/Inter" {
		if !strings.Contains("|getlogddos|getlogvirus|getlogips|getlogwaf|getloglockip|", "|"+opt+"|") {
			reply(w, 400, nil)
			return
		}
		reply(w, 200, map[string]any{"rows": []any{}, "total": 0})
		return
	}
	s.manage(w, opt, payload)
}

func observedManageOption(opt string) bool {
	switch opt {
	case "addsafepolicy",
		"addsecurityprotectpolicy",
		"addurlwhitepolicy",
		"addwhitepolicy",
		"clearcountersafepolicy",
		"clearcountersecurityprotectpolicy",
		"delallurlwhitepolicy",
		"delallwhitepolicy",
		"deleteallsafepolicy",
		"deleteallsecurityprotectpolicy",
		"deletesafepolicy",
		"deletesecurityprotectpolicy",
		"deleteurlwhitepolicy",
		"deletewhitepolicy",
		"editsafepolicy",
		"editstatussafepolicy",
		"editstatussecurityprotectpolicy",
		"editstatusurlwhitepolicy",
		"editurlwhitepolicy",
		"editwhitepolicy",
		"getdetailsafepolicy",
		"getdetailsecurityprotectpolicy",
		"getdetailurlwhitepolicy",
		"getdetailwhitepolicy",
		"getlistsafepolicy",
		"getlistsecurityprotectpolicy",
		"getlisturlwhitepolicy",
		"getlistwhitepolicy",
		"insertsafepolicy",
		"movesafepolicy",
		"movesecurityprotectpolicy":
		return true
	default:
		return false
	}
}

func (s *server) manage(w http.ResponseWriter, opt string, payload map[string]any) {
	if !observedManageOption(opt) {
		reply(w, 400, nil)
		return
	}
	verbs := []string{"getlist", "getdetail", "deleteall", "delall", "clearcounter", "editstatus", "insert", "delete", "move", "edit", "add"}
	verb, kind := "", ""
	for _, v := range verbs {
		if strings.HasPrefix(opt, v) {
			verb, kind = v, strings.TrimPrefix(opt, v)
			break
		}
	}
	if kind != "safepolicy" && kind != "securityprotectpolicy" && kind != "whitepolicy" && kind != "urlwhitepolicy" {
		reply(w, 400, nil)
		return
	}
	objects := s.objects[kind]
	if objects == nil {
		objects = map[string]map[string]any{}
		s.objects[kind] = objects
	}
	name, _ := payload["name"].(string)
	if name == "" {
		name, _ = payload["rule_name"].(string)
	}
	switch verb {
	case "getlist":
		rows := []any{}
		for _, item := range objects {
			rows = append(rows, item)
		}
		reply(w, 200, map[string]any{"rows": rows, "total": len(rows)})
	case "getdetail":
		item, ok := objects[name]
		if !ok {
			reply(w, 404, nil)
			return
		}
		reply(w, 200, item)
	case "add", "insert", "edit":
		if name == "" {
			reply(w, 400, nil)
			return
		}
		objects[name] = payload
		reply(w, 200, map[string]any{})
	case "delete":
		delete(objects, name)
		reply(w, 200, map[string]any{})
	case "deleteall", "delall":
		s.objects[kind] = map[string]map[string]any{}
		reply(w, 200, map[string]any{})
	case "move", "clearcounter", "editstatus":
		// Ordering/counter semantics are not inferred from the opaque native payload.
		reply(w, 422, nil)
	default:
		reply(w, 400, nil)
	}
}
