// Package eppmock 严格按照《360 EPP-OpenAPI 7361+ 使用手册》实现独立的协议级模拟服务端：
// 1. GET /openapi/statistics/gettoken 校验 md5(AppKey+nonce+AppSecret+stime) 签名并签发带 TTL 的 accessToken；
// 2. 全部 24 个 POST 表单业务接口校验 token，并将响应体按 Base64(4字节头 + AES-256-CBC-PKCS7(fitBytes(AppSecret,32), fitBytes(IV,16), json)) 加密返回。
package eppmock

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5" // 仅用于模拟 360 EPP gettoken 厂商协议签名校验，不用于任何凭据存储。
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Config struct {
	AppName   string
	AppKey    string
	AppSecret string
	IV        string
	TokenTTL  time.Duration
	Now       func() time.Time
}

func (c Config) withDefaults() Config {
	if strings.TrimSpace(c.AppName) == "" {
		c.AppName = "secfabric-epp-app"
	}
	if strings.TrimSpace(c.AppKey) == "" {
		c.AppKey = "fake-epp-app-key"
	}
	if strings.TrimSpace(c.AppSecret) == "" {
		c.AppSecret = "fake-epp-secret-key-for-mock-only-1234567890"
	}
	if strings.TrimSpace(c.IV) == "" {
		c.IV = "a1q86422V5x9m2k1"
	}
	if c.TokenTTL <= 0 {
		c.TokenTTL = 30 * time.Minute
	}
	if c.Now == nil {
		c.Now = time.Now
	}
	return c
}

type Server struct {
	cfg    Config
	mux    *http.ServeMux
	mu     sync.RWMutex
	tokens map[string]time.Time
}

func New(cfg Config) *Server {
	cfg = cfg.withDefaults()
	s := &Server{
		cfg:    cfg,
		mux:    http.NewServeMux(),
		tokens: map[string]time.Time{},
	}
	s.registerRoutes()
	return s
}

func (s *Server) Config() Config { return s.cfg }

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

// ExpireAllTokens 主动使已签发的所有会话令牌失效，用于验证调用方遇到 token expired 时的自动重登闭环。
func (s *Server) ExpireAllTokens() {
	s.mu.Lock()
	clear(s.tokens)
	s.mu.Unlock()
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": "epp360-mock", "version": "V11.0.0.07361"})
	})
	s.mux.HandleFunc("/openapi/statistics/gettoken", s.handleGetToken)

	postRoutes := map[string]func(*http.Request) (any, error){
		"/openapi/statistics/getmygrouptree":          s.handleGetMyGroupTree,
		"/openapi/statistics/pcinfo":                  s.handlePCInfo,
		"/openapi/statistics/assetstat":               s.handleAssetStat,
		"/openapi/statistics/eppversion":              s.handleEPPVersion,
		"/openapi/statistics/virus":                   s.handleVirusLibDist,
		"/openapi/statistics/patchlibversion":         s.handlePatchLibDist,
		"/openapi/statistics/serverinfo":              s.handleServerInfo,
		"/openapi/statistics/lictermcount":            s.handleLicTermCount,
		"/openapi/statistics/gettermvirusresult":      s.handleVirusTrend,
		"/openapi/statistics/getkbresult":             s.handlePatchTrend,
		"/openapi/statistics/violations":              s.handleViolations,
		"/openapi/statistics/upgradelogclient":        s.handleConsoleVersion,
		"/openapi/statistics/upgradelogvirus":         s.handleConsoleVirusVer,
		"/openapi/statistics/upgradelogkb":            s.handleConsolePatchVer,
		"/openapi/securitycheck/getSecurityCheckInfo": s.handleSecurityCheckInfo,
		"/openapi/statistics/grouplist":               s.handleGroupList,
		"/openapi/statistics/pcinfolist":              s.handlePCInfoList,
		"/openapi/statistics/software":                s.handleSoftware,
		"/openapi/statistics/hostkb":                  s.handleHostKB,
		"/openapi/statistics/getdeviceinfo":           s.handleDeviceInfo,
		"/openapi/statistics/getasset":                s.handleAssetReg,
		"/openapi/statistics/upgradelogkb_pd":         s.handleConsolePatchVerV2,
		"/openapi/statistics/getresourcemonitor":      s.handleResourceMonitor,
		"/openapi/statistics/centerinfo":              s.handleCenterInfo,
	}
	for path, fn := range postRoutes {
		s.mux.HandleFunc(path, s.wrapBusinessPost(fn))
	}
}

func (s *Server) handleGetToken(w http.ResponseWriter, r *http.Request) {
	now := s.cfg.Now()
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"errno": 1, "data": nil, "errmsg": "error: method not allowed", "timestamp": now.Unix()})
		return
	}
	q := r.URL.Query()
	appKey := q.Get("app_key")
	appName := q.Get("app_name")
	nonce := q.Get("nonce")
	stime := q.Get("stime")
	sign := strings.ToLower(strings.TrimSpace(q.Get("sign")))

	if appKey == "" || appName == "" || nonce == "" || stime == "" || sign == "" {
		writeJSON(w, http.StatusOK, map[string]any{"errno": 1, "data": nil, "errmsg": "error: missing required query parameters", "timestamp": now.Unix()})
		return
	}
	if appKey != s.cfg.AppKey || appName != s.cfg.AppName {
		writeJSON(w, http.StatusOK, map[string]any{"errno": 1, "data": nil, "errmsg": "error: invalid app_key or app_name", "timestamp": now.Unix()})
		return
	}
	expected := md5Hex(appKey + nonce + s.cfg.AppSecret + stime)
	if sign != expected {
		writeJSON(w, http.StatusOK, map[string]any{"errno": 1, "data": nil, "errmsg": "error: invalid sign", "timestamp": now.Unix()})
		return
	}

	raw := make([]byte, 16)
	_, _ = rand.Read(raw)
	token := "epp_" + hex.EncodeToString(raw)
	s.mu.Lock()
	s.purgeExpiredLocked(now)
	s.tokens[token] = now.Add(s.cfg.TokenTTL)
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"errno": 0,
		"data": map[string]any{
			"accessToken": token,
			"expiresIn":   int(s.cfg.TokenTTL.Seconds()),
		},
		"errmsg":    "success",
		"timestamp": now.Unix(),
	})
}

func (s *Server) wrapBusinessPost(fn func(*http.Request) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		now := s.cfg.Now()
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"errno": 1, "data": nil, "errmsg": "error: method not allowed", "timestamp": now.Unix()})
			return
		}
		if err := r.ParseForm(); err != nil {
			writeJSON(w, http.StatusOK, map[string]any{"errno": 1, "data": nil, "errmsg": "error: malformed form payload", "timestamp": now.Unix()})
			return
		}
		token := strings.TrimSpace(r.FormValue("token"))
		if !s.validToken(token, now) {
			writeJSON(w, http.StatusOK, map[string]any{"errno": 1, "data": nil, "errmsg": "error: token expired", "timestamp": now.Unix()})
			return
		}
		payload, err := fn(r)
		if err != nil {
			writeJSON(w, http.StatusOK, map[string]any{"errno": 1, "data": nil, "errmsg": "error: " + err.Error(), "timestamp": now.Unix()})
			return
		}
		plain, err := json.Marshal(payload)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"errno": 1, "data": nil, "errmsg": "error: encode response failed", "timestamp": now.Unix()})
			return
		}
		encrypted, err := EncryptData(plain, s.cfg.AppSecret, s.cfg.IV)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"errno": 1, "data": nil, "errmsg": "error: encrypt response failed", "timestamp": now.Unix()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"errno":     0,
			"data":      encrypted,
			"errmsg":    "success",
			"timestamp": now.Unix(),
		})
	}
}

func (s *Server) validToken(token string, now time.Time) bool {
	if token == "" {
		return false
	}
	s.mu.RLock()
	exp, ok := s.tokens[token]
	s.mu.RUnlock()
	return ok && now.Before(exp)
}

func (s *Server) purgeExpiredLocked(now time.Time) {
	for k, exp := range s.tokens {
		if !now.Before(exp) {
			delete(s.tokens, k)
		}
	}
}

// EncryptData 按 360 EPP OpenSSL 兼容规则加密业务报文：
// Base64("tv%D" + AES-256-CBC-PKCS7(fitBytes(appSecret, 32), fitBytes(iv, 16), plainJSON))。
func EncryptData(plainJSON []byte, appSecret, iv string) (string, error) {
	key := fitBytes([]byte(appSecret), 32)
	ivBytes := fitBytes([]byte(iv), 16)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	padded := pkcs7Pad(plainJSON, aes.BlockSize)
	ciphertext := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, ivBytes).CryptBlocks(ciphertext, padded)

	envelope := make([]byte, 4+len(ciphertext))
	copy(envelope[:4], []byte("tv%D"))
	copy(envelope[4:], ciphertext)
	return base64.StdEncoding.EncodeToString(envelope), nil
}

func fitBytes(in []byte, size int) []byte {
	out := make([]byte, size)
	copy(out, in)
	return out
}

func pkcs7Pad(data []byte, blockSize int) []byte {
	pad := blockSize - (len(data) % blockSize)
	return append(slices.Clone(data), bytes.Repeat([]byte{byte(pad)}, pad)...)
}

func md5Hex(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// --- 24 个业务接口处理器 ---

func (s *Server) handleConsoleVersion(*http.Request) (any, error) {
	return map[string]any{"version": "V11.0.0.07361"}, nil
}

func (s *Server) handleServerInfo(*http.Request) (any, error) {
	return map[string]any{
		"mem_total":        "31.42GB",
		"mem_real_percent": "24.09%",
		"uptime":           "86 天 11 小时 20 分钟",
		"hd_usage":         "31.82%",
		"cpu_usage":        "20.12%",
		"cpu_detail":       "Intel(R) Xeon(R) Silver 4214 CPU @ 2.20GHz",
		"database_info":    "mysql-5.7.39",
		"disk_total":       "500.00GB",
	}, nil
}

func (s *Server) handleCenterInfo(*http.Request) (any, error) {
	return map[string]any{
		"name": "安全管控中心",
		"cid":  "500eb1873548ccc6652fb9fd58175155",
	}, nil
}

func (s *Server) handleGroupList(*http.Request) (any, error) {
	groups := seedGroups()
	return map[string]any{"list": groups, "total": len(groups)}, nil
}

func (s *Server) handlePCInfoList(r *http.Request) (any, error) {
	gid := strings.TrimSpace(r.FormValue("gid"))
	cols := parseCSVSet(r.FormValue("columns"))
	all := seedEndpoints()
	filtered := make([]map[string]any, 0, len(all))
	for _, item := range all {
		if gid != "" && fmt.Sprint(item["group_id"]) != gid {
			continue
		}
		if len(cols) == 0 {
			filtered = append(filtered, maps.Clone(item))
			continue
		}
		projected := map[string]any{}
		for k, v := range item {
			if cols[k] {
				projected[k] = v
			}
		}
		filtered = append(filtered, projected)
	}
	paged := paginateSlice(filtered, r.FormValue("page_index"), r.FormValue("page_size"), 10)
	return map[string]any{"list": paged, "total": len(filtered)}, nil
}

func (s *Server) handleSoftware(r *http.Request) (any, error) {
	m2Set, err := requireM2Set(r)
	if err != nil {
		return nil, err
	}
	filtered := filterByM2(seedSoftware(), m2Set)
	paged := paginateSlice(filtered, r.FormValue("page_index"), r.FormValue("page_size"), 100)
	return map[string]any{"list": paged, "total": len(filtered)}, nil
}

func (s *Server) handleHostKB(r *http.Request) (any, error) {
	m2Set, err := requireM2Set(r)
	if err != nil {
		return nil, err
	}
	filtered := filterByM2(seedPatches(), m2Set)
	return map[string]any{"list": filtered, "total": len(filtered)}, nil
}

func (s *Server) handleDeviceInfo(r *http.Request) (any, error) {
	m2Set, err := requireM2Set(r)
	if err != nil {
		return nil, err
	}
	filtered := filterByM2(seedHardware(), m2Set)
	return map[string]any{"list": filtered, "total": len(filtered)}, nil
}

func (s *Server) handleAssetReg(r *http.Request) (any, error) {
	m2Set, err := requireM2Set(r)
	if err != nil {
		return nil, err
	}
	filtered := filterByM2(seedAssetRegistrations(), m2Set)
	return map[string]any{"list": filtered, "total": len(filtered)}, nil
}

func (s *Server) handleSecurityCheckInfo(r *http.Request) (any, error) {
	m2 := strings.TrimSpace(r.FormValue("m2"))
	if m2 == "" {
		return nil, fmt.Errorf("missing required parameter m2")
	}
	checks := seedSecurityChecks()
	record, ok := checks[m2]
	if !ok {
		return map[string]any{
			"m2":                 m2,
			"check_time":         "",
			"pass_item_sum":      0,
			"fail_item_sum":      0,
			"exception_item_sum": 0,
			"score":              100,
			"level":              4,
			"source":             "cycle",
			"result":             1,
			"detail":             []map[string]any{},
		}, nil
	}
	out := maps.Clone(record)
	if strings.TrimSpace(r.FormValue("detail")) != "1" {
		delete(out, "detail")
	}
	return out, nil
}

func (s *Server) handleViolations(*http.Request) (any, error) {
	items := seedViolations()
	return map[string]any{"list": items, "total": len(items)}, nil
}

func (s *Server) handleResourceMonitor(r *http.Request) (any, error) {
	all := seedResourceMonitor()
	if rawM2s := strings.TrimSpace(r.FormValue("m2s")); rawM2s != "" {
		all = filterByM2(all, parseCSVSet(rawM2s))
	}
	paged := paginateSlice(all, r.FormValue("page_index"), r.FormValue("page_size"), 100)
	return map[string]any{"list": paged, "total": len(all)}, nil
}

func (s *Server) handleGetMyGroupTree(r *http.Request) (any, error) {
	platType := strings.TrimSpace(r.FormValue("plat_type"))
	endpoints := filterByPlatType(seedEndpoints(), platType)
	counts := map[string]int{}
	for _, ep := range endpoints {
		counts[fmt.Sprint(ep["group_id"])]++
	}
	list := []map[string]any{}
	for _, g := range seedGroups() {
		gid, _ := strconv.Atoi(fmt.Sprint(g["gid"]))
		list = append(list, map[string]any{
			"id":         gid,
			"group_name": g["gname"],
			"total":      counts[fmt.Sprint(g["gid"])],
		})
	}
	return map[string]any{"list": list, "total": len(endpoints)}, nil
}

func (s *Server) handlePCInfo(*http.Request) (any, error) {
	endpoints := seedEndpoints()
	return []map[string]any{
		{"systemname": "Windows Server 2019 Datacenter", "count": "1", "percent": "20.00%", "plat_type": 2},
		{"systemname": "CentOS Linux release 7.9.2009 (Core)", "count": "1", "percent": "20.00%", "plat_type": 2},
		{"systemname": "Kylin Linux Advanced Server V10", "count": "1", "percent": "20.00%", "plat_type": 1},
		{"systemname": "Windows 10 Enterprise", "count": "1", "percent": "20.00%", "plat_type": 2},
		{"systemname": "Windows 11 Pro", "count": strconv.Itoa(len(endpoints) - 4), "percent": "20.00%", "plat_type": 2},
	}, nil
}

func (s *Server) handleAssetStat(*http.Request) (any, error) {
	total := len(seedEndpoints())
	return map[string]any{
		"reg_term_count":       total,
		"scan_term_count":      total,
		"add_term_count":       total,
		"inactive_term_count":  1,
		"all_term_count":       total,
		"uninstall_term_count": 0,
		"reg_term_rate":        "100%",
		"group_name":           "全网终端",
	}, nil
}

func (s *Server) handleEPPVersion(*http.Request) (any, error) {
	list := []map[string]any{
		{"epp_version": "10.0.0.7361", "plat_id": 1, "plat_name": "windows", "count": 2, "percent": "40.00%", "plat_type": 2},
		{"epp_version": "10.0.0.7352", "plat_id": 1, "plat_name": "windows", "count": 1, "percent": "20.00%", "plat_type": 2},
		{"epp_version": "10.0.0.7361", "plat_id": 2, "plat_name": "linux", "count": 1, "percent": "20.00%", "plat_type": 2},
		{"epp_version": "10.0.0.7361", "plat_id": 5, "plat_name": "kylin", "count": 1, "percent": "20.00%", "plat_type": 1},
	}
	return map[string]any{"list": list, "total": 5}, nil
}

func (s *Server) handleVirusLibDist(*http.Request) (any, error) {
	return []map[string]any{
		{"plat_id": "1", "virus_time": "2026-10-01", "count": "2", "percent": "40.00%", "plat_type": 2},
		{"plat_id": "1", "virus_time": "2026-09-15", "count": "1", "percent": "20.00%", "plat_type": 2},
		{"plat_id": "2", "virus_time": "2026-10-01", "count": "2", "percent": "40.00%", "plat_type": 1},
	}, nil
}

func (s *Server) handlePatchLibDist(*http.Request) (any, error) {
	list := []map[string]any{
		{"plat_id": 4, "plat_name": "windows server", "patch_library_ver": "1.11.0.1054", "count": 1, "percent": "20.00%", "plat_type": 2},
		{"plat_id": 1, "plat_name": "windows", "patch_library_ver": "1.10.0.1147", "count": 2, "percent": "40.00%", "plat_type": 2},
		{"plat_id": 2, "plat_name": "linux", "patch_library_ver": "2026-09-25", "count": 2, "percent": "40.00%", "plat_type": 1},
	}
	return map[string]any{"list": list, "total": 5}, nil
}

func (s *Server) handleLicTermCount(*http.Request) (any, error) {
	return []map[string]any{
		{"plat_id": 1, "plat_name": "Windows", "fun_count": 1000, "fun_end_time": 1899820800, "m2_count": 2, "m2_online_count": 1, "plat_type": 2},
		{"plat_id": 4, "plat_name": "Windows Server", "fun_count": 500, "fun_end_time": 1899820800, "m2_count": 1, "m2_online_count": 1, "plat_type": 2},
		{"plat_id": 2, "plat_name": "Linux", "fun_count": 500, "fun_end_time": 1899820800, "m2_count": 2, "m2_online_count": 2, "plat_type": 1},
	}, nil
}

func (s *Server) handleVirusTrend(*http.Request) (any, error) {
	return map[string]any{
		"list": []map[string]any{
			{"date": "2026-09-26", "repaired": 3, "unrepaired": 0, "ignored": 0},
			{"date": "2026-09-27", "repaired": 1, "unrepaired": 0, "ignored": 0},
			{"date": "2026-09-28", "repaired": 0, "unrepaired": 0, "ignored": 0},
			{"date": "2026-09-29", "repaired": 2, "unrepaired": 1, "ignored": 0},
			{"date": "2026-09-30", "repaired": 5, "unrepaired": 0, "ignored": 1},
			{"date": "2026-10-01", "repaired": 4, "unrepaired": 0, "ignored": 0},
			{"date": "2026-10-02", "repaired": 2, "unrepaired": 0, "ignored": 0},
		},
	}, nil
}

func (s *Server) handlePatchTrend(*http.Request) (any, error) {
	return map[string]any{
		"list": []map[string]any{
			{"date": "2026-09-26", "repaired": 12, "unrepaired": 4, "ignored": 1},
			{"date": "2026-09-27", "repaired": 8, "unrepaired": 4, "ignored": 1},
			{"date": "2026-09-28", "repaired": 0, "unrepaired": 4, "ignored": 1},
			{"date": "2026-09-29", "repaired": 15, "unrepaired": 3, "ignored": 1},
			{"date": "2026-09-30", "repaired": 6, "unrepaired": 3, "ignored": 1},
			{"date": "2026-10-01", "repaired": 9, "unrepaired": 3, "ignored": 1},
			{"date": "2026-10-02", "repaired": 5, "unrepaired": 3, "ignored": 1},
		},
	}, nil
}

func (s *Server) handleConsoleVirusVer(*http.Request) (any, error) {
	return []map[string]any{
		{"name": "Windows 病毒库版本", "plat_name": "Windows", "version": "2026-10-01", "plat_type": 2},
		{"name": "Linux 病毒库版本", "plat_name": "Linux", "version": "2026-10-01", "plat_type": 2},
		{"name": "信创病毒库版本", "plat_name": "Kylin", "version": "2026-10-01", "plat_type": 1},
	}, nil
}

func (s *Server) handleConsolePatchVer(*http.Request) (any, error) {
	return map[string]any{
		"WinSrv2019": "1.11.0.1054",
		"Win10":      "1.10.0.1147",
		"Win11":      "1.10.0.1147",
	}, nil
}

func (s *Server) handleConsolePatchVerV2(*http.Request) (any, error) {
	return []map[string]any{
		{"name": "WinSrv2019", "version": "1.11.0.1054", "plat_type": 2},
		{"name": "Win10", "version": "1.10.0.1147", "plat_type": 2},
		{"name": "Linux", "version": "2026-09-25", "plat_type": 2},
		{"name": "国产系统", "version": "2026.09.20.0911", "plat_type": 1},
	}, nil
}

func requireM2Set(r *http.Request) (map[string]bool, error) {
	raw := strings.TrimSpace(r.FormValue("m2s"))
	set := parseCSVSet(raw)
	if len(set) == 0 {
		return nil, fmt.Errorf("missing required parameter m2s")
	}
	return set, nil
}

func parseCSVSet(raw string) map[string]bool {
	out := map[string]bool{}
	for _, part := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out[trimmed] = true
		}
	}
	return out
}

func filterByM2(items []map[string]any, m2Set map[string]bool) []map[string]any {
	out := []map[string]any{}
	for _, item := range items {
		if m2Set[fmt.Sprint(item["m2"])] {
			out = append(out, maps.Clone(item))
		}
	}
	return out
}

func filterByPlatType(items []map[string]any, platType string) []map[string]any {
	if platType == "" {
		return items
	}
	out := []map[string]any{}
	for _, item := range items {
		if fmt.Sprint(item["plat_type"]) == platType {
			out = append(out, item)
		}
	}
	return out
}

func paginateSlice(items []map[string]any, rawPageIndex, rawPageSize string, defaultSize int) []map[string]any {
	pageIndex := 0
	if rawPageIndex != "" {
		if parsed, err := strconv.Atoi(rawPageIndex); err == nil && parsed >= 0 {
			pageIndex = parsed
		}
	}
	pageSize := defaultSize
	if rawPageSize != "" {
		if parsed, err := strconv.Atoi(rawPageSize); err == nil && parsed >= 1 {
			pageSize = parsed
		}
	}
	start := pageIndex * pageSize
	if start >= len(items) {
		return []map[string]any{}
	}
	end := min(start+pageSize, len(items))
	return items[start:end]
}
