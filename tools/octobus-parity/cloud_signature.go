package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

type cloudAuthorization struct {
	credential    []string
	signedHeaders string
	signature     string
}

func isCloudSignature(algorithm string) bool {
	return algorithm == "tencent-tc3-hmac-sha256" || algorithm == "volcengine-hmac-sha256" || algorithm == "baidu-bce-v1"
}

func verifyCloudSignature(algorithm string, r RecordedRequest, credentials map[string]any) ([]string, error) {
	if r.Method == "" || r.Path == "" || r.Host == "" {
		return nil, fmt.Errorf("missing cloud request context")
	}
	switch algorithm {
	case "tencent-tc3-hmac-sha256":
		return verifyTC3Signature(r, credentials)
	case "volcengine-hmac-sha256":
		return verifyVolcengineSignature(r, credentials)
	case "baidu-bce-v1":
		return verifyBCESignature(r, credentials)
	default:
		return nil, fmt.Errorf("unsupported cloud signature algorithm")
	}
}

func parseCloudAuthorization(value, algorithm string) (cloudAuthorization, error) {
	var auth cloudAuthorization
	parts := strings.Split(value, ", ")
	if len(parts) != 3 || !strings.HasPrefix(parts[0], algorithm+" Credential=") || !strings.HasPrefix(parts[1], "SignedHeaders=") || !strings.HasPrefix(parts[2], "Signature=") {
		return auth, fmt.Errorf("invalid cloud authorization")
	}
	auth.credential = strings.Split(strings.TrimPrefix(parts[0], algorithm+" Credential="), "/")
	auth.signedHeaders = strings.TrimPrefix(parts[1], "SignedHeaders=")
	auth.signature = strings.TrimPrefix(parts[2], "Signature=")
	if slices.Contains(auth.credential, "") || !validSHA256Hex(auth.signature) {
		return auth, fmt.Errorf("invalid cloud credential or signature")
	}
	return auth, nil
}

func verifyTC3Signature(r RecordedRequest, credentials map[string]any) ([]string, error) {
	auth, err := parseCloudAuthorization(firstString(r.Headers["authorization"]), "TC3-HMAC-SHA256")
	if err != nil {
		return nil, err
	}
	id, key := cloudCredential(credentials, "secret_id"), cloudCredential(credentials, "secret_key")
	if id == "" || key == "" || len(auth.credential) != 4 || auth.credential[0] != id || auth.credential[3] != "tc3_request" {
		return nil, fmt.Errorf("invalid TC3 credential")
	}
	timestamp := firstString(r.Headers["x-tc-timestamp"])
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || seconds <= 0 || strconv.FormatInt(seconds, 10) != timestamp || time.Unix(seconds, 0).UTC().Format("2006-01-02") != auth.credential[1] {
		return nil, fmt.Errorf("invalid TC3 timestamp or scope")
	}
	if auth.signedHeaders != "content-type;host" && auth.signedHeaders != "content-type;host;x-tc-action" {
		return nil, fmt.Errorf("unsupported TC3 signed headers")
	}
	canonical, err := cloudCanonicalRequest(r, auth.signedHeaders, true)
	if err != nil {
		return nil, err
	}
	signingKey := cloudHMAC([]byte("TC3"+key), auth.credential[1:]...)
	message := strings.Join([]string{"TC3-HMAC-SHA256", timestamp, strings.Join(auth.credential[1:], "/"), digestSHA256(canonical)}, "\n")
	if !cloudSignatureMatches(signingKey, message, auth.signature) {
		return nil, fmt.Errorf("TC3 signature mismatch")
	}
	return []string{"headers/authorization", "headers/x-tc-timestamp"}, nil
}

func verifyVolcengineSignature(r RecordedRequest, credentials map[string]any) ([]string, error) {
	auth, err := parseCloudAuthorization(firstString(r.Headers["authorization"]), "HMAC-SHA256")
	if err != nil {
		return nil, err
	}
	id, key := cloudCredential(credentials, "access_key_id"), cloudCredential(credentials, "secret_access_key")
	if id == "" || key == "" || len(auth.credential) != 5 || auth.credential[0] != id || auth.credential[4] != "request" {
		return nil, fmt.Errorf("invalid Volcengine credential")
	}
	timestamp := firstString(r.Headers["x-date"])
	date, err := time.Parse("20060102T150405Z", timestamp)
	if err != nil || date.Format("20060102") != auth.credential[1] {
		return nil, fmt.Errorf("invalid Volcengine timestamp or scope")
	}
	if auth.signedHeaders != "content-type;host;x-content-sha256;x-date" {
		return nil, fmt.Errorf("unsupported Volcengine signed headers")
	}
	if firstString(r.Headers["x-content-sha256"]) != digestSHA256(r.RawBody) {
		return nil, fmt.Errorf("Volcengine body digest mismatch")
	}
	canonical, err := cloudCanonicalRequest(r, auth.signedHeaders, false)
	if err != nil {
		return nil, err
	}
	signingKey := cloudHMAC([]byte(key), auth.credential[1:]...)
	message := strings.Join([]string{"HMAC-SHA256", timestamp, strings.Join(auth.credential[1:], "/"), digestSHA256(canonical)}, "\n")
	if !cloudSignatureMatches(signingKey, message, auth.signature) {
		return nil, fmt.Errorf("Volcengine signature mismatch")
	}
	return []string{"headers/authorization", "headers/x-date", "headers/x-content-sha256"}, nil
}

func verifyBCESignature(r RecordedRequest, credentials map[string]any) ([]string, error) {
	parts := strings.Split(firstString(r.Headers["authorization"]), "/")
	id, key := cloudCredential(credentials, "access_key"), cloudCredential(credentials, "secret_key")
	if len(parts) != 6 || parts[0] != "bce-auth-v1" || id == "" || key == "" || parts[1] != id || !validSHA256Hex(parts[5]) {
		return nil, fmt.Errorf("invalid BCE credential")
	}
	if _, err := time.Parse("2006-01-02T15:04:05Z", parts[2]); err != nil || parts[2] != firstString(r.Headers["x-bce-date"]) {
		return nil, fmt.Errorf("invalid BCE timestamp")
	}
	expires, err := strconv.ParseUint(parts[3], 10, 32)
	if err != nil || expires == 0 || strconv.FormatUint(expires, 10) != parts[3] {
		return nil, fmt.Errorf("invalid BCE expiration")
	}
	if parts[4] != "content-type;host;x-bce-date" {
		return nil, fmt.Errorf("unsupported BCE signed headers")
	}
	headers, err := cloudCanonicalHeaders(r, parts[4], false, true)
	if err != nil {
		return nil, err
	}
	canonical := strings.Join([]string{r.Method, r.Path, cloudCanonicalQuery(r.Query), strings.TrimSuffix(headers, "\n")}, "\n")
	// BCE uses the hexadecimal text of the first HMAC as its second HMAC key.
	// A raw 32-byte intermediate key is a different, incompatible algorithm.
	signingKey := []byte(hex.EncodeToString(cloudHMAC([]byte(key), strings.Join(parts[:4], "/"))))
	if !cloudSignatureMatches(signingKey, canonical, parts[5]) {
		return nil, fmt.Errorf("BCE signature mismatch")
	}
	return []string{"headers/authorization", "headers/x-bce-date"}, nil
}

func cloudCanonicalRequest(r RecordedRequest, signed string, lowercase bool) (string, error) {
	headers, err := cloudCanonicalHeaders(r, signed, lowercase, false)
	if err != nil {
		return "", err
	}
	return strings.Join([]string{r.Method, r.Path, cloudCanonicalQuery(r.Query), headers, signed, digestSHA256(r.RawBody)}, "\n"), nil
}

func cloudCanonicalHeaders(r RecordedRequest, signed string, lowercase, escape bool) (string, error) {
	var headers strings.Builder
	for _, name := range strings.Split(signed, ";") {
		value := firstString(r.Headers[name])
		if name == "host" {
			value = r.Host
		}
		value = strings.TrimSpace(value)
		if value == "" {
			return "", fmt.Errorf("missing or ambiguous cloud signing header")
		}
		if lowercase {
			value = strings.ToLower(value)
		}
		if escape {
			value = cloudURLEscape(value)
		}
		headers.WriteString(name + ":" + value + "\n")
	}
	return headers.String(), nil
}

func cloudCanonicalQuery(query map[string][]string) string {
	pairs := []string{}
	for key, values := range query {
		for _, value := range values {
			pairs = append(pairs, cloudURLEscape(key)+"="+cloudURLEscape(value))
		}
	}
	slices.Sort(pairs)
	return strings.Join(pairs, "&")
}

func cloudURLEscape(value string) string {
	return strings.ReplaceAll(url.QueryEscape(value), "+", "%20")
}
func cloudCredential(credentials map[string]any, name string) string {
	value, _ := credentials[name].(string)
	return value
}
func validSHA256Hex(value string) bool {
	decoded, err := hex.DecodeString(value)
	return err == nil && len(decoded) == sha256.Size && value == strings.ToLower(value)
}
func cloudHMAC(key []byte, messages ...string) []byte {
	for _, message := range messages {
		mac := hmac.New(sha256.New, key)
		_, _ = mac.Write([]byte(message))
		key = mac.Sum(nil)
	}
	return key
}
func cloudSignatureMatches(key []byte, message, signature string) bool {
	return hmac.Equal([]byte(hex.EncodeToString(cloudHMAC(key, message))), []byte(signature))
}

// Keep service, region, expiration, identity and signed-header selection visible
// after verification. Replacing all of Authorization would erase these inputs.
func preserveCloudAuthorization(root any, index int, algorithm string, r RecordedRequest) {
	authorization := firstString(r.Headers["authorization"])
	marker := "<independently-verified>"
	switch algorithm {
	case "tencent-tc3-hmac-sha256", "volcengine-hmac-sha256":
		parts := strings.Split(authorization, ", ")
		credential := strings.Split(parts[0], "/")
		credential[1] = marker
		authorization = strings.Join(credential, "/") + ", " + parts[1] + ", Signature=" + marker
	case "baidu-bce-v1":
		parts := strings.Split(authorization, "/")
		parts[2], parts[5] = marker, marker
		authorization = strings.Join(parts, "/")
	default:
		return
	}
	request := root.(map[string]any)["requests"].([]any)[index].(map[string]any)
	request["headers"].(map[string]any)["authorization"] = []any{authorization}
}
