package middleware

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/JimWen/secfabric/internal/app/restful/internal/httpio"
	"github.com/JimWen/secfabric/internal/auth"
)

// Peek at the exact username key without changing the downstream strict parser.
// Missing/malformed names still consume the IP bucket, and never cause a lookup.
func (g *Guard) limitLoginPair(r *http.Request) error {
	if r.Body == nil {
		return nil
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, httpio.MaxBodyBytes+1))
	var limit *http.MaxBytesError
	if int64(len(raw)) > httpio.MaxBodyBytes || errors.As(err, &limit) {
		return httpio.StatusError(413, "SF_REQUEST_TOO_LARGE", "Request body exceeds 64 KiB")
	}
	if err != nil {
		return auth.Invalid("Invalid request body")
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))
	var fields map[string]json.RawMessage
	var username string
	if json.Unmarshal(raw, &fields) != nil || json.Unmarshal(fields["username"], &username) != nil {
		return nil
	}
	// Hashing bounds retained key size even for deliberately oversized usernames.
	digest := sha256.Sum256([]byte(g.clientIPs.IP(r) + "\x00" + username))
	if wait := g.loginPair.take(hex.EncodeToString(digest[:])); wait > 0 {
		return limited(wait)
	}
	return nil
}
