package main

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Session keys come from the same fixed, independently authored login reply
// returned to both implementations, never from either client's signature.
func signatureSecrets(c Case) map[string]any {
	values := copyMap(c.SFP.Secret)
	for _, key := range []string{"secret_id", "access_key_id", "access_key"} {
		if _, exists := values[key]; !exists {
			values[key] = c.SFP.Config[key]
		}
	}
	for _, route := range c.Upstream {
		if route.Method != "POST" {
			continue
		}
		body, _ := route.Body.(map[string]any)
		if route.Path == "/v1/api/auth" {
			data, _ := body["data"].(map[string]any)
			values["session_com_id"], values["session_token"], values["session_sign_key"] = data["comId"], data["jwt"], data["signKey"]
		}
		if route.Path == "/rest/v3/token" {
			values["session_token"] = body["token"]
			values["session_sign_key"] = firstSessionKey(body)
		}
	}
	return values
}

func firstSessionKey(body map[string]any) any {
	for _, key := range []string{"seceret_key", "secretKey", "secret_key"} {
		if value, ok := body[key].(string); ok && value != "" {
			return value
		}
	}
	return nil
}

func verifySessionSignature(algorithm string, r RecordedRequest, secret map[string]any) ([]string, error) {
	login := map[string]string{"qingteng-sha1": "/v1/api/auth", "nsfocus-waf-v3": "/rest/v3/token"}[algorithm]
	if r.Method == "POST" && r.Path == login {
		return nil, nil
	}
	get := func(key string) string { value, _ := secret[key].(string); return value }
	head := func(key string) string { return firstString(r.Headers[key]) }
	token, key, timestamp := get("session_token"), get("session_sign_key"), head("timestamp")
	if token == "" || key == "" || head("authorization") != "Bearer "+token {
		return nil, fmt.Errorf("invalid session signing identity")
	}
	if _, err := strconv.ParseInt(timestamp, 10, 64); err != nil {
		return nil, fmt.Errorf("invalid session signing timestamp")
	}
	if algorithm == "qingteng-sha1" {
		return verifyQingtengSignature(r, get("session_com_id"), key, timestamp)
	}
	return verifyNSFocusSignature(r, token, key, timestamp)
}

func verifyQingtengSignature(r RecordedRequest, comID, key, timestamp string) ([]string, error) {
	if comID == "" || firstString(r.Headers["comid"]) != comID {
		return nil, fmt.Errorf("invalid session company identity")
	}
	payload := r.RawBody
	if r.Method == "GET" {
		payload = ""
		for _, name := range sortedQueryKeys(r.Query) {
			if len(r.Query[name]) != 1 {
				return nil, fmt.Errorf("ambiguous signed query")
			}
			payload += name + r.Query[name][0]
		}
	}
	expected := sha1Digest(comID + payload + timestamp + key)
	if !hmac.Equal([]byte(expected), []byte(firstString(r.Headers["sign"]))) {
		return nil, fmt.Errorf("session signature mismatch")
	}
	return []string{"headers/sign", "headers/timestamp"}, nil
}

func verifyNSFocusSignature(r RecordedRequest, token, key, timestamp string) ([]string, error) {
	nonce := firstString(r.Headers["nonce"])
	if nonce == "" || !strings.HasPrefix(r.Path, "/rest/v3/") {
		return nil, fmt.Errorf("invalid session nonce or route")
	}
	queryHash, bodyHash := "", ""
	if len(r.Query) > 0 {
		pairs := [][2]string{}
		for _, name := range sortedQueryKeys(r.Query) {
			if len(r.Query[name]) != 1 {
				return nil, fmt.Errorf("ambiguous signed query")
			}
			pairs = append(pairs, [2]string{name, r.Query[name][0]})
		}
		var raw strings.Builder
		encoder := json.NewEncoder(&raw)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(pairs); err != nil {
			return nil, err
		}
		queryHash = md5HexDigest(strings.TrimSuffix(raw.String(), "\n"))
	}
	if r.RawBody != "" {
		bodyHash = md5HexDigest(r.RawBody)
	}
	parts := []string{token, key, nonce, timestamp, md5HexDigest(strings.TrimPrefix(r.Path, "/rest/v3")), queryHash, bodyHash}
	slices.Sort(parts)
	expected := sha1Digest(strings.Join(parts, ""))
	if !hmac.Equal([]byte(expected), []byte(firstString(r.Headers["signature"]))) {
		return nil, fmt.Errorf("session signature mismatch")
	}
	return []string{"headers/signature", "headers/nonce", "headers/timestamp"}, nil
}

func sha1Digest(value string) string {
	sum := sha1.Sum([]byte(value))
	return hex.EncodeToString(sum[:])
}

func md5HexDigest(value string) string {
	sum := md5.Sum([]byte(value))
	return hex.EncodeToString(sum[:])
}
