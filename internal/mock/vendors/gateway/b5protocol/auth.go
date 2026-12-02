package b5protocol

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/mock/protocol"
)

func digest(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
func mac(key []byte, value string) []byte {
	h := hmac.New(sha256.New, key)
	_, _ = h.Write([]byte(value))
	return h.Sum(nil)
}
func eq(actual, expected string) bool {
	return actual != "" && hmac.Equal([]byte(actual), []byte(expected))
}
func authorized(kind, key string, r *http.Request, body []byte) bool {
	switch kind {
	case "apikey":
		return eq(r.Header.Get("X-API-KEY"), key)
	case "huawei-ccm", "huawei-dns":
		return huawei(kind, key, r, string(body))
	case "tencent":
		return tencent(key, r, string(body))
	case "ctyun":
		return ctyun(key, r, string(body))
	}
	return false
}
func huawei(kind, key string, r *http.Request, body string) bool {
	date := r.Header.Get("X-Sdk-Date")
	if _, err := time.Parse("20060102T150405Z", date); err != nil {
		return false
	}
	names := "host;x-sdk-date"
	canonicalHeaders := "host:" + r.Host + "\nx-sdk-date:" + date + "\n"
	if kind == "huawei-dns" {
		names = "content-type;" + names
		canonicalHeaders = "content-type:" + r.Header.Get("Content-Type") + "\n" + canonicalHeaders
	}
	// SC-S19: signing normalizes the URI and adds its trailing slash.
	uri, query := protocol.HuaweiSigningParts(r.URL)
	canonical := strings.Join([]string{r.Method, uri, query, canonicalHeaders, names, digest(body)}, "\n")
	sig := hex.EncodeToString(mac([]byte(key), "SDK-HMAC-SHA256\n"+date+"\n"+digest(canonical)))
	return eq(r.Header.Get("Authorization"), "SDK-HMAC-SHA256 Access=fake-access-key, SignedHeaders="+names+", Signature="+sig)
}
func tencent(key string, r *http.Request, body string) bool {
	timestamp := r.Header.Get("X-TC-Timestamp")
	date, err := time.Parse("2006-01-02", strings.Split(strings.TrimPrefix(r.Header.Get("Authorization"), "TC3-HMAC-SHA256 Credential=fake-access-key/"), "/")[0])
	if err != nil {
		return false
	}
	day := date.Format("2006-01-02")
	scope := day + "/ssl/tc3_request"
	headers := "content-type:" + r.Header.Get("Content-Type") + "\nhost:" + r.Host + "\n"
	canonical := strings.Join([]string{r.Method, r.URL.EscapedPath(), "", headers, "content-type;host", digest(body)}, "\n")
	signingKey := mac(mac(mac([]byte("TC3"+key), day), "ssl"), "tc3_request")
	sig := hex.EncodeToString(mac(signingKey, strings.Join([]string{"TC3-HMAC-SHA256", timestamp, scope, digest(canonical)}, "\n")))
	return eq(r.Header.Get("Authorization"), "TC3-HMAC-SHA256 Credential=fake-access-key/"+scope+", SignedHeaders=content-type;host, Signature="+sig)
}
func ctyun(key string, r *http.Request, body string) bool {
	date := r.Header.Get("Eop-date")
	if _, err := time.Parse("20060102T150405Z", date); err != nil {
		return false
	}
	nonce := r.Header.Get("ctyun-eop-request-id")
	if nonce == "" {
		return false
	}
	signingKey := mac(mac(mac([]byte(key), date), "fake-access-key"), date[:8])
	preimage := "ctyun-eop-request-id:" + nonce + "\neop-date:" + date + "\n\n" + strings.ReplaceAll(r.URL.RawQuery, "+", "%20") + "\n" + digest(body)
	sig := base64.StdEncoding.EncodeToString(mac(signingKey, preimage))
	return eq(r.Header.Get("Eop-Authorization"), "fake-access-key Headers=ctyun-eop-request-id;eop-date Signature="+sig)
}
