package onesig

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"

	"github.com/JimWen/secfabric/internal/mock/protocol"
)

// healthSession implements only the existing package's legacy probe contract.
// Signed data and mutation endpoints still require their own HMAC authentication.
func (s *simulator) healthSession(w http.ResponseWriter, r *http.Request) bool {
	auth := protocol.Auth{Style: "cookie-session", Credential: s.credential, Username: "demo"}
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/v3/captcha":
		respond(w, 200, 0, "ok", map[string]any{"enableCaptcha": false, "enableTotp": false})
	case r.Method == http.MethodGet && r.URL.Path == "/v3/pubkey":
		s.publicKey(w)
	case r.Method == http.MethodPost && r.URL.Path == "/v3/login":
		if !s.login(w, r) {
			respond(w, 401, 401, "invalid credentials", nil)
			return true
		}
		s.sessionActive = true
		http.SetCookie(w, &http.Cookie{Name: "SESSIONID", Value: protocol.Token(s.credential), Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
		respond(w, 200, 0, "ok", map[string]any{})
	case r.Method == http.MethodGet && r.URL.Path == "/v3/basic/version",
		r.Method == http.MethodPost && r.URL.Path == "/v3/logout":
		if !s.sessionActive || !auth.Authorized(r) {
			respond(w, 401, 401, "invalid session", nil)
			return true
		}
		if r.URL.Path == "/v3/logout" {
			s.sessionActive = false
		}
		// The probe only asserts HTTP success; no real firmware version is invented.
		respond(w, 200, 0, "ok", map[string]any{})
	default:
		return false
	}
	return true
}

func (s *simulator) publicKey(w http.ResponseWriter) {
	if s.privateKey == nil {
		key, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			respond(w, 500, 500, "key generation failed", nil)
			return
		}
		s.privateKey = key
	}
	encoded, err := x509.MarshalPKIXPublicKey(&s.privateKey.PublicKey)
	if err != nil {
		respond(w, 500, 500, "key encoding failed", nil)
		return
	}
	public := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: encoded})
	respond(w, 200, 0, "ok", map[string]any{"pubkey": string(public)})
}

func (s *simulator) login(w http.ResponseWriter, r *http.Request) bool {
	var body struct{ Username, Password string }
	if s.credential == "" || json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body) != nil || body.Username != "demo" {
		return false
	}
	password := []byte(body.Password)
	if s.privateKey != nil {
		encrypted, err := base64.StdEncoding.DecodeString(body.Password)
		if err != nil {
			return false
		}
		password, err = rsa.DecryptOAEP(sha256.New(), rand.Reader, s.privateKey, encrypted, nil)
		if err != nil {
			return false
		}
	}
	return hmac.Equal(password, []byte(s.credential))
}
