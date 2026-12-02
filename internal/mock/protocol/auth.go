// Package protocol contains reusable authentication and pagination primitives.
// Vendor handlers own their response envelope and endpoint semantics.
package protocol

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
)

type Auth struct{ Style, Credential, Username string }

func equal(a, b string) bool { return hmac.Equal([]byte(a), []byte(b)) }
func Token(key string) string {
	v := sha256.Sum256([]byte("demo-session:" + key))
	return hex.EncodeToString(v[:])
}
func Signature(key, payload string) string {
	m := hmac.New(sha256.New, []byte(key))
	_, _ = m.Write([]byte(payload))
	return hex.EncodeToString(m.Sum(nil))
}
func (a Auth) Authorized(r *http.Request) bool {
	if a.Credential == "" {
		return false
	}
	switch a.Style {
	case "apikey-header":
		return equal(r.Header.Get("X-API-Key"), a.Credential)
	case "apikey-query":
		return equal(r.URL.Query().Get("api_key"), a.Credential)
	case "basic":
		u, p, ok := r.BasicAuth()
		return ok && u == a.Username && equal(p, a.Credential)
	case "login-token":
		return equal(r.Header.Get("Authorization"), "Bearer "+Token(a.Credential))
	case "cookie-session":
		c, err := r.Cookie("SESSIONID")
		return err == nil && equal(c.Value, Token(a.Credential))
	case "hmac":
		return equal(r.Header.Get("X-Signature"), Signature(a.Credential, r.URL.Path+"?"+r.URL.RawQuery))
	case "jsonrpc-token":
		return jsonRPCToken(r, Token(a.Credential))
	}
	return false
}
func jsonRPCToken(r *http.Request, token string) bool {
	if r.Body == nil {
		return false
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 64*1024+1))
	// Restore every byte read, including malformed or oversized input, so the
	// endpoint can apply its own validation after authentication.
	r.Body = struct {
		io.Reader
		io.Closer
	}{io.MultiReader(bytes.NewReader(body), r.Body), r.Body}
	if err != nil || len(body) > 64*1024 {
		return false
	}
	var value struct {
		Auth string `json:"auth"`
	}
	return json.Unmarshal(body, &value) == nil && equal(value.Auth, token)
}

// Login validates bounded JSON credentials and rejects empty configured secrets.
func (a Auth) Login(w http.ResponseWriter, r *http.Request) bool {
	var body struct{ Username, Password string }
	return a.Credential != "" && r.Method == http.MethodPost && json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body) == nil && body.Username == a.Username && equal(body.Password, a.Credential)
}
