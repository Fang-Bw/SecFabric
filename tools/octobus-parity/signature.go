package main

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/JimWen/secfabric/internal/mock/protocol"
)

type SignatureProof struct {
	RuleID              string `json:"ruleId"`
	Algorithm           string `json:"algorithm"`
	Request             int    `json:"request"`
	ReferenceBodySHA256 string `json:"referenceBodySHA256"`
	SFPBodySHA256       string `json:"sfpBodySHA256"`
	ReferenceValid      bool   `json:"referenceValid"`
	SFPValid            bool   `json:"sfpValid"`
}

// Verify both observations with the same fixture credentials before replacing
// only cryptographic representations. Original observations remain untouched.
func recomputeSignatures(ctx context.Context, left, right Observation, secret map[string]any, rules []Rule) (any, any, []SignatureProof, error) {
	a, err := jsonValue(left)
	if err != nil {
		return nil, nil, nil, err
	}
	b, err := jsonValue(right)
	if err != nil {
		return nil, nil, nil, err
	}
	proofs := []SignatureProof{}
	for _, rule := range rules {
		if rule.Type != "signature-recompute" {
			continue
		}
		if err = validateRule(rule); err != nil {
			return nil, nil, nil, err
		}
		if len(left.Requests) == 0 || len(left.Requests) != len(right.Requests) {
			return nil, nil, nil, fmt.Errorf("signature rule requires paired requests")
		}
		for i, l := range left.Requests {
			if err = ctx.Err(); err != nil {
				return nil, nil, nil, err
			}
			r := right.Requests[i]
			if isCloudSignature(rule.Algorithm) && l.Host != r.Host {
				return nil, nil, nil, fmt.Errorf("cloud signature rule requires equal hosts")
			}
			diffs, e := compare(l.Body, r.Body, nil)
			if e != nil || len(diffs) > 0 || l.Method != r.Method || l.Path != r.Path {
				return nil, nil, nil, fmt.Errorf("signature rule requires equal methods, paths and body semantics")
			}
			fields, e := verifySignature(rule.Algorithm, l, secret)
			if e != nil {
				return nil, nil, nil, fmt.Errorf("reference signature invalid (%s request %d)", rule.ID, i)
			}
			other, e := verifySignature(rule.Algorithm, r, secret)
			if e != nil || !slices.Equal(fields, other) {
				return nil, nil, nil, fmt.Errorf("SFP signature invalid (%s request %d)", rule.ID, i)
			}
			if len(fields) == 0 {
				continue // The equal login request itself is not signed.
			}
			for _, field := range fields {
				signatureMarker(a, i, field)
				signatureMarker(b, i, field)
			}
			preserveCloudAuthorization(a, i, rule.Algorithm, l)
			preserveCloudAuthorization(b, i, rule.Algorithm, r)
			proofs = append(proofs, SignatureProof{rule.ID, rule.Algorithm, i, digestSHA256(l.RawBody), digestSHA256(r.RawBody), true, true})
		}
	}
	return a, b, proofs, nil
}
func signatureMarker(root any, index int, field string) {
	request := root.(map[string]any)["requests"].([]any)[index].(map[string]any)
	parts := strings.SplitN(field, "/", 2)
	request[parts[0]].(map[string]any)[parts[1]] = []any{"<independently-verified>"}
}
func verifySignature(algorithm string, r RecordedRequest, secret map[string]any) ([]string, error) {
	get := func(name string) string { value, _ := secret[name].(string); return value }
	head := func(name string) string { return firstString(r.Headers[name]) }
	query := func(name string) string { return firstString(r.Query[name]) }
	var expected, actual string
	var fields []string
	switch algorithm {
	case "ctyun-eop-hmac-sha256":
		return verifyEOPSignature(r, secret)
	case "tencent-tc3-hmac-sha256", "volcengine-hmac-sha256", "baidu-bce-v1":
		return verifyCloudSignature(algorithm, r, secret)
	case "qingteng-sha1", "nsfocus-waf-v3":
		return verifySessionSignature(algorithm, r, secret)
	case "huawei-sdk-hmac-sha256":
		date := head("x-sdk-date")
		if get("ak") == "" || get("sk") == "" || date == "" || r.Host == "" {
			return nil, fmt.Errorf("missing signing input")
		}
		canonicalHeaders := "content-type:" + head("content-type") + "\nhost:" + r.Host + "\nx-sdk-date:" + date + "\n"
		parsed, err := url.ParseRequestURI(r.Path)
		if err != nil {
			return nil, fmt.Errorf("invalid signing path")
		}
		parsed.RawQuery = url.Values(r.Query).Encode()
		uri, canonicalQuery := protocol.HuaweiSigningParts(parsed)
		canonical := strings.Join([]string{r.Method, uri, canonicalQuery, canonicalHeaders, "content-type;host;x-sdk-date", digestSHA256(r.RawBody)}, "\n")
		sign := hmacHex(get("sk"), strings.Join([]string{"SDK-HMAC-SHA256", date, digestSHA256(canonical)}, "\n"))
		expected = "SDK-HMAC-SHA256 Access=" + get("ak") + ", SignedHeaders=content-type;host;x-sdk-date, Signature=" + sign
		actual = head("authorization")
		fields = []string{"headers/authorization"}
	case "hress":
		parts := strings.Split(head("authorization"), ":")
		if len(parts) != 3 || parts[0] != "HRESS"+get("secret_id") || get("secret_id") == "" || get("secret_key") == "" {
			return nil, fmt.Errorf("invalid HRESS identity")
		}
		if _, err := strconv.ParseInt(parts[1], 10, 64); err != nil {
			return nil, err
		}
		if !hmac.Equal([]byte(head("content-md5")), []byte(digestMD5(r.RawBody))) {
			return nil, fmt.Errorf("body digest mismatch")
		}
		expected = hressSignature(get("secret_id"), get("secret_key"), parts[1], r.Method, r.Path, r.RawBody)
		actual = head("authorization")
		fields = []string{"headers/authorization", "headers/content-md5"}
	case "atrust-hmac-sha256":
		if get("app_id") == "" || get("app_secret") == "" || head("x-ca-key") != get("app_id") || head("x-ca-timestamp") == "" || head("x-ca-nonce") == "" {
			return nil, fmt.Errorf("invalid aTrust signing inputs")
		}
		parts := []string{}
		for _, k := range sortedQueryKeys(r.Query) {
			for _, v := range r.Query[k] {
				parts = append(parts, k+"="+v)
			}
		}
		queryText := strings.Join(parts, "&")
		parts = []string{}
		if queryText != "" {
			parts = append(parts, queryText)
		}
		if r.RawBody != "" {
			parts = append(parts, r.RawBody)
		}
		message := r.Path
		if len(parts) > 0 {
			message += "?" + strings.Join(parts, "&")
		}
		key := "appId=" + get("app_id") + "&appSecret=" + get("app_secret") + "&timestamp=" + head("x-ca-timestamp") + "&nonce=" + head("x-ca-nonce")
		expected = hmacHex(key, message)
		actual = head("x-ca-sign")
		fields = []string{"headers/x-ca-sign"}
	case "onesig-hmac-sha1":
		if get("api_key") == "" || get("api_secret") == "" || query("apikey") != get("api_key") || query("timestamp") == "" {
			return nil, fmt.Errorf("invalid OneSIG signing inputs")
		}
		mac := hmac.New(sha1.New, []byte(get("api_secret")))
		_, _ = mac.Write([]byte(get("api_key") + query("timestamp")))
		expected = base64.StdEncoding.EncodeToString(mac.Sum(nil))
		actual = query("sign")
		fields = []string{"query/sign"}
	default:
		return nil, fmt.Errorf("unsupported signature algorithm")
	}
	if !hmac.Equal([]byte(expected), []byte(actual)) {
		return nil, fmt.Errorf("signature mismatch")
	}
	return fields, nil
}
func firstString(values []string) string {
	if len(values) != 1 {
		return ""
	}
	return values[0]
}
func sortedQueryKeys(values map[string][]string) []string {
	keys := []string{}
	for k := range values {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
func digestSHA256(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
func digestMD5(value string) string {
	sum := md5.Sum([]byte(value))
	return base64.StdEncoding.EncodeToString(sum[:])
}
func hmacHex(key, value string) string {
	mac := hmac.New(sha256.New, []byte(key))
	_, _ = mac.Write([]byte(value))
	return hex.EncodeToString(mac.Sum(nil))
}
func hressSignature(id, key, expires, method, path, body string) string {
	mac := hmac.New(sha1.New, []byte(key))
	_, _ = mac.Write([]byte(strings.Join([]string{id, expires, method, digestMD5(body), strings.TrimPrefix(path, "/")}, "\n")))
	return "HRESS" + id + ":" + expires + ":" + strings.ReplaceAll(url.QueryEscape(base64.StdEncoding.EncodeToString(mac.Sum(nil))), "+", "%20")
}
