// Package mockvendor contains independent signed Volcengine fixtures.
package mockvendor

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

func New(_ int64, credential string) http.Handler {
	return Signed("waf", "2023-12-25", credential, strings.Fields("ListDomain ListLoadBalancer QueryAttackAnalysisWithRuleAggLb QueryAttackSecurityEvent QueryFlowOverviewLb QueryProtectionOverviewLb ListCustomPage ListVulnerabilityRule GetVulnerabilityConfig ListCustomBotConfig GetTLSConfig ListWafServiceCertificate ListBlockRule ListAllowRule"))
}

// Signed checks the actual transmitted bytes and uses no preloaded story data.
func Signed(service, version, credential string, actions []string) http.Handler {
	allowed := map[string]bool{}
	for _, action := range actions {
		allowed[action] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" || !allowed[r.URL.Query().Get("Action")] || r.URL.Query().Get("Version") != version {
			http.NotFound(w, r)
			return
		}
		if r.Method != "POST" && r.Method != "GET" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			http.Error(w, "invalid body", 400)
			return
		}
		if !validSignature(r, body, credential, service) {
			http.Error(w, "invalid signature", 401)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{"ResponseMetadata": map[string]any{"RequestId": "fixture-request"}, "Result": map[string]any{}}); err != nil {
			return
		}
	})
}

func validSignature(r *http.Request, body []byte, key, service string) bool {
	stamp := r.Header.Get("X-Date")
	if _, err := time.Parse("20060102T150405Z", stamp); err != nil {
		return false
	}
	hash := digest(body)
	if r.Header.Get("X-Content-Sha256") != hash || r.Header.Get("Content-Type") != "application/json" {
		return false
	}
	auth := r.Header.Get("Authorization")
	start := "HMAC-SHA256 Credential="
	if !strings.HasPrefix(auth, start) {
		return false
	}
	credential, rest, ok := strings.Cut(strings.TrimPrefix(auth, start), ", SignedHeaders=")
	if !ok {
		return false
	}
	id, scope, ok := strings.Cut(credential, "/")
	if !ok || id == "" {
		return false
	}
	segments := strings.Split(scope, "/")
	if len(segments) != 4 || segments[0] != stamp[:8] || segments[2] != service || segments[3] != "request" {
		return false
	}
	signed, sig, ok := strings.Cut(rest, ", Signature=")
	if !ok || signed != "content-type;host;x-content-sha256;x-date" {
		return false
	}
	canonical := strings.Join([]string{r.Method, r.URL.EscapedPath(), strings.ReplaceAll(r.URL.Query().Encode(), "+", "%20"), "content-type:application/json\nhost:" + r.Host + "\nx-content-sha256:" + hash + "\nx-date:" + stamp + "\n", signed, hash}, "\n")
	signing := []byte(key)
	for _, part := range segments {
		signing = mac(signing, part)
	}
	expected := hex.EncodeToString(mac(signing, strings.Join([]string{"HMAC-SHA256", stamp, scope, digest([]byte(canonical))}, "\n")))
	return hmac.Equal([]byte(expected), []byte(sig))
}
func digest(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }
func mac(key []byte, text string) []byte {
	h := hmac.New(sha256.New, key)
	_, _ = h.Write([]byte(text))
	return h.Sum(nil)
}
