package mockvendor

import (
	"crypto/sha1"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// New creates a local SIP fixture with validated login hashes and token queries.
func New(seed int64, credential string) http.Handler {
	token := fmt.Sprintf("fixture-sip-%d", seed)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/sangforinter/v1/auth/party/login" && r.Method == http.MethodPost {
			login(w, r, credential, token)
			return
		}
		if subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("token")), []byte(token)) != 1 {
			http.Error(w, "authentication required", 401)
			return
		}
		from, e1 := strconv.ParseInt(r.URL.Query().Get("fromActionTime"), 10, 64)
		to, e2 := strconv.ParseInt(r.URL.Query().Get("toActionTime"), 10, 64)
		count, e3 := strconv.Atoi(r.URL.Query().Get("maxCount"))
		if e1 != nil || e2 != nil || e3 != nil || from >= to || count < 1 || count > 10000 {
			http.Error(w, "invalid pull range", 400)
			return
		}
		ip := fmt.Sprintf("192.0.2.%d", 1+uint64(seed)%200)
		rows := map[string]map[string]any{
			"riskevent":             {"ip": ip, "eventDes": "Fixture security observation", "priority": 3},
			"riskbusiness":          {"ip": ip, "riskLevel": 3, "dealStatus": 0, "groupName": "fixture-business"},
			"riskterminal":          {"ip": ip, "fallLevel": 2, "hostName": "fixture-terminal"},
			"business":              {"assetIp": ip, "system": "FixtureOS", "findType": "fixture", "status": 0},
			"terminal":              {"ip": ip, "hostName": "fixture-client", "findType": "fixture", "type": 3},
			"ipgroup":               {"name": "fixture-group", "type": 1, "ipRange": []string{ip + "-" + ip}},
			"weakpasswd":            {"ip": ip, "weakType": "Fixture weak credential", "user": "fixture-user", "dstPort": 21},
			"hole":                  {"ip": ip, "holeName": "Fixture vulnerability", "level": 3, "holeId": 7101},
			"plaintexttransmission": {"ip": ip, "url": "http://fixture.invalid/login", "level": 2, "ruleId": "fixture-rule"},
		}
		row, ok := rows[strings.TrimPrefix(r.URL.Path, "/sangforinter/v1/data/")]
		if !ok || r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		write(w, map[string]any{"code": 0, "data": map[string]any{"items": []any{row}, "count": 1}})
	})
}

func login(w http.ResponseWriter, r *http.Request, key, token string) {
	var in struct {
		Rand         int64  `json:"rand"`
		UserName     string `json:"userName"`
		PlatformName string `json:"platformName"`
		Auth         string `json:"auth"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); err != nil {
		http.Error(w, "invalid login", 400)
		return
	}
	hash := sha1.Sum([]byte(strconv.FormatInt(in.Rand, 10) + key + "sangfor3party" + in.UserName))
	if in.UserName == "" || in.PlatformName == "" || subtle.ConstantTimeCompare([]byte(in.Auth), []byte(hex.EncodeToString(hash[:]))) != 1 {
		http.Error(w, "authentication failed", 403)
		return
	}
	write(w, map[string]any{"code": 0, "data": map[string]any{"token": token}})
}

func write(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
