// Package protocol provides independently authored Aliyun wire fixtures.
package protocol

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

type Action struct {
	Method   string
	Required []string
	Response map[string]any
}

// New validates actual transmitted authentication before selecting fixture data.
// It intentionally makes no ownership, concurrency or rollback guarantees.
func New(credential, version string, pop bool, actions map[string]Action) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "/" {
			reject(w, "InvalidPath")
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			reject(w, "InvalidBody")
			return
		}
		values := r.URL.Query()
		action := r.Header.Get("X-Acs-Action")
		valid := verifyACS(r, body, credential, version)
		if pop {
			if r.Method == "POST" {
				if len(values) != 0 || r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
					reject(w, "InvalidPlacement")
					return
				}
				values, err = url.ParseQuery(string(body))
			} else if len(body) > 0 {
				reject(w, "InvalidBody")
				return
			}
			if err != nil {
				reject(w, "InvalidForm")
				return
			}
			action = values.Get("Action")
			valid = verifyPOP(r.Method, values, credential, version)
		} else if len(body) > 0 {
			reject(w, "InvalidBody")
			return
		}
		if !valid {
			reject(w, "SignatureDoesNotMatch")
			return
		}
		spec, ok := actions[action]
		if !ok || r.Method != spec.Method {
			reject(w, "InvalidAction")
			return
		}
		for _, k := range spec.Required {
			if values.Get(k) == "" {
				reject(w, "MissingParameter")
				return
			}
		}
		_ = json.NewEncoder(w).Encode(spec.Response)
	})
}
func reject(w http.ResponseWriter, code string) {
	_ = json.NewEncoder(w).Encode(map[string]string{"Code": code, "Message": "synthetic request rejected"})
}
func escape(s string) string { return strings.ReplaceAll(url.QueryEscape(s), "+", "%20") }
func verifyPOP(method string, v url.Values, key, version string) bool {
	if v.Get("AccessKeyId") != "fake-b2-access-id" || v.Get("Version") != version || v.Get("SignatureMethod") != "HMAC-SHA1" || v.Get("SignatureVersion") != "1.0" || v.Get("Format") != "JSON" || v.Get("SignatureNonce") == "" {
		return false
	}
	if _, err := time.Parse(time.RFC3339, v.Get("Timestamp")); err != nil {
		return false
	}
	keys := make([]string, 0, len(v))
	for k, values := range v {
		if len(values) != 1 {
			return false
		}
		if k != "Signature" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	pairs := make([]string, 0, len(keys))
	for _, k := range keys {
		pairs = append(pairs, escape(k)+"="+escape(v.Get(k)))
	}
	m := hmac.New(sha1.New, []byte(key+"&"))
	_, _ = io.WriteString(m, method+"&%2F&"+escape(strings.Join(pairs, "&")))
	return hmac.Equal([]byte(base64.StdEncoding.EncodeToString(m.Sum(nil))), []byte(v.Get("Signature")))
}
func hash(b []byte) string { v := sha256.Sum256(b); return hex.EncodeToString(v[:]) }
func verifyACS(r *http.Request, body []byte, key, version string) bool {
	if r.Header.Get("X-Acs-Version") != version || r.Header.Get("X-Acs-Signature-Nonce") == "" || r.Header.Get("X-Acs-Content-Sha256") != hash(body) {
		return false
	}
	if _, err := time.Parse(time.RFC3339, r.Header.Get("X-Acs-Date")); err != nil {
		return false
	}
	names := []string{"host", "x-acs-action", "x-acs-content-sha256", "x-acs-date", "x-acs-signature-nonce", "x-acs-version"}
	lines := make([]string, 0, len(names))
	for _, k := range names {
		v := r.Header.Get(k)
		if k == "host" {
			v = r.Host
		}
		if v == "" {
			return false
		}
		lines = append(lines, k+":"+strings.TrimSpace(v)+"\n")
	}
	query := r.URL.Query()
	pairs := make([]string, 0, len(query))
	for k, v := range query {
		if len(v) != 1 {
			return false
		}
		pairs = append(pairs, escape(k)+"="+escape(v[0]))
	}
	sort.Strings(pairs)
	canonical := strings.Join([]string{r.Method, r.URL.EscapedPath(), strings.Join(pairs, "&"), strings.Join(lines, ""), strings.Join(names, ";"), hash(body)}, "\n")
	m := hmac.New(sha256.New, []byte(key))
	_, _ = io.WriteString(m, "ACS3-HMAC-SHA256\n"+hash([]byte(canonical)))
	expected := "ACS3-HMAC-SHA256 Credential=fake-b2-access-id,SignedHeaders=" + strings.Join(names, ";") + ",Signature=" + hex.EncodeToString(m.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(r.Header.Get("Authorization")))
}
