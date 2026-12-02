// Package sangformock supplies independent protocol checks for the Sangfor fixture servers.
package sangformock

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"unicode"
	"unicode/utf16"
)

// VerifyXDR authenticates the transmitted bytes, including UTF-8 and whitespace.
// The two API generations use distinct payload ordering rules.
func VerifyXDR(r *http.Request, key string, v2 bool) ([]byte, bool) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		return nil, false
	}
	names := "content-type;sdk-content-type;sdk-host;sign-date"
	if !v2 {
		names = "accept;" + names
	}
	auth := r.Header.Get("Authorization")
	prefix := "algorithm=HMAC-SHA256, Access="
	if !strings.HasPrefix(auth, prefix) || r.Header.Get("sdk-host") != r.Host {
		return body, false
	}
	parts := strings.Split(strings.TrimPrefix(auth, prefix), ", ")
	if len(parts) != 3 || parts[0] == "" || parts[1] != "SignedHeaders="+names {
		return body, false
	}
	date := r.Header.Get("sign-date")
	if date == "" {
		return body, false
	}
	path := r.URL.EscapedPath()
	if v2 {
		path = strings.ReplaceAll(url.QueryEscape(path), "%2F", "/")
	}
	if !strings.HasSuffix(path, "/") {
		path += "/"
	}
	query := strings.ReplaceAll(r.URL.RawQuery, "+", "%20")
	var lines []string
	lines = append(lines, r.Method, path, query)
	for _, name := range strings.Split(names, ";") {
		lines = append(lines, name+":"+r.Header.Get(name))
	}
	lines = append(lines, names, upperHash(orderedPayload(body, v2)))
	canonical := strings.Join(lines, "\n")
	mac := hmac.New(sha256.New, []byte(key))
	_, _ = mac.Write([]byte("HMAC-SHA256\n" + date + "\n" + upperHash([]byte(canonical))))
	expected := "Signature=" + strings.ToUpper(hex.EncodeToString(mac.Sum(nil)))
	return body, hmac.Equal([]byte(parts[2]), []byte(expected))
}

func orderedPayload(body []byte, v2 bool) []byte {
	if v2 {
		out := make([]byte, 0, len(body))
		for _, b := range body {
			if b != ' ' {
				out = append(out, b)
			}
		}
		sort.Slice(out, func(i, j int) bool { return int8(out[i]) < int8(out[j]) })
		return out
	}
	var chars []rune
	for _, r := range string(body) {
		if !unicode.IsSpace(r) {
			chars = append(chars, r)
		}
	}
	units := utf16.Encode(chars)
	sort.Slice(units, func(i, j int) bool { return units[i] < units[j] })
	return []byte(string(utf16.Decode(units)))
}

func upperHash(raw []byte) string {
	h := sha256.Sum256(raw)
	return strings.ToUpper(hex.EncodeToString(h[:]))
}
