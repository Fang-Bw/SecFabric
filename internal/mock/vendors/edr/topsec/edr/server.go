package mockvendor

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// Public synthetic protocol material for this simulator, never device defaults.
const DemoAESKey = "fake0123456789012345678901234567"
const DemoAESIV = "fake012345678901"
const DemoSignSalt = "fake-b3-protocol-salt"

// New validates encrypted login/client requests and returns the supported plain
// JSON response variant. It never claims encrypted-response compatibility.
func New(_ int64, credential string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/auth/token" {
			serveLogin(w, r, credential)
			return
		}
		if !authorized(r, credential) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/api/v1/getCustomList" {
			serveClients(w, r)
			return
		}
		if r.Method != "GET" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if r.URL.Path != "/api/v1/view/system_view" && r.URL.Path != "/api/v1/audit/stat" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"cpu_usage": 12}})
	})
}

func authorized(r *http.Request, credential string) bool {
	if r.Header.Get("Authorization") != "Bearer "+credential {
		return false
	}
	q := r.URL.Query()
	stamp, err := strconv.ParseInt(q.Get("stime"), 10, 64)
	if err != nil || stamp <= 0 || len(q.Get("nonce")) != 8 {
		return false
	}
	if _, err := strconv.ParseUint(q.Get("nonce"), 10, 32); err != nil {
		return false
	}
	sum := md5.Sum([]byte(credential + q.Get("stime") + q.Get("nonce") + DemoSignSalt))
	return subtle.ConstantTimeCompare([]byte(q.Get("sign")), []byte(hex.EncodeToString(sum[:]))) == 1
}

func serveLogin(w http.ResponseWriter, r *http.Request, credential string) {
	payload, err := encryptedBody(r)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	digest := strings.TrimSpace(credential)
	for round := 0; round < 6; round++ {
		if round < 3 {
			sum := md5.Sum([]byte(digest))
			digest = hex.EncodeToString(sum[:])
			continue
		}
		sum := sha256.Sum256([]byte(digest))
		digest = hex.EncodeToString(sum[:])
	}
	valid := len(payload) == 6 && payload["ng-cloud"] == true && payload["username"] == "demo" && payload["password"] == strings.ToUpper(digest) && payload["captcha"] == "" && payload["tenant_id"] == "" && payload["captcha_id"] == ""
	if !valid {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"token": credential})
}

func serveClients(w http.ResponseWriter, r *http.Request) {
	payload, err := encryptedBody(r)
	if err != nil || r.URL.Query().Get("collection") != "terminalManager" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	rows := []any{}
	match := false
	if id, ok := payload["client_id"].(string); ok && id != "" && len(payload) == 1 {
		match = id == "client-71"
	} else {
		page, present := payload["page"].(float64)
		size, sized := payload["page_size"].(float64)
		_, first := payload["first_load"].(bool)
		if len(payload) != 3 || !present || !sized || !first || page < 1 || size < 1 || size > 200 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		match = page == 1
	}
	if match {
		rows = append(rows, map[string]any{"client_id": "client-71", "client_ip": "192.0.2.71", "hostname": "fake-topsec-host", "os_name": "Linux", "os_version": "fake-1", "status": 1})
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"list": rows, "total": 1}})
}

func encryptedBody(r *http.Request) (map[string]any, error) {
	if r.Method != "POST" || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return nil, fmt.Errorf("JSON POST required")
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 100000))
	if err != nil {
		return nil, err
	}
	var wrapper map[string]string
	if err = json.Unmarshal(raw, &wrapper); err != nil || len(wrapper) != 1 {
		return nil, fmt.Errorf("encrypted envelope required")
	}
	ciphertext, err := base64.StdEncoding.DecodeString(wrapper["encryptStr"])
	if err != nil || len(ciphertext) == 0 || len(ciphertext)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("invalid ciphertext")
	}
	block, err := aes.NewCipher([]byte(DemoAESKey))
	if err != nil {
		return nil, err
	}
	clear := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, []byte(DemoAESIV)).CryptBlocks(clear, ciphertext)
	padding := int(clear[len(clear)-1])
	if padding < 1 || padding > aes.BlockSize || !bytes.Equal(clear[len(clear)-padding:], bytes.Repeat([]byte{byte(padding)}, padding)) {
		return nil, fmt.Errorf("invalid padding")
	}
	var payload map[string]any
	err = json.Unmarshal(clear[:len(clear)-padding], &payload)
	return payload, err
}
