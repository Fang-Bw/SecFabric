package executor

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

// decryptResponse decodes encrypted vendor response envelopes in Go before the
// Response CEL stage runs, keeping secret.* inaccessible to output expressions.
func (e *Executor) decryptResponse(ctx context.Context, spec pkgspec.ResponseDecrypt, resp *response, vars map[string]any, maxBytes int64) (*response, error) {
	key, err := e.text(ctx, expr.Authentication, spec.Key, vars, false)
	if err != nil {
		return nil, failure("SF_EXPR_EVAL", "response decrypt key expression failed", nil)
	}
	iv, err := e.text(ctx, expr.Authentication, spec.IV, vars, false)
	if err != nil {
		return nil, failure("SF_EXPR_EVAL", "response decrypt iv expression failed", nil)
	}
	rawText, present, err := extractCiphertext(resp.body, spec.Field)
	if err != nil {
		return nil, err
	}
	if !present || rawText == "" {
		return resp, nil
	}
	decoded, err := decodeCiphertext(rawText, spec.Encoding)
	if err != nil {
		return nil, err
	}
	if spec.StripPrefixBytes < 0 || len(decoded) < spec.StripPrefixBytes {
		return nil, failure("SF_UPSTREAM_PROTOCOL", "encrypted response payload is shorter than stripPrefixBytes", nil)
	}
	ciphertext := decoded[spec.StripPrefixBytes:]
	if len(ciphertext) == 0 || len(ciphertext)%aes.BlockSize != 0 || (maxBytes > 0 && int64(len(ciphertext)) > maxBytes) {
		return nil, failure("SF_UPSTREAM_PROTOCOL", "encrypted response payload has invalid block length", nil)
	}
	keyBytes, ivBytes, err := normalizeAESKeyIV(spec.Algorithm, spec.KeyMode, []byte(key), []byte(iv))
	if err != nil {
		return nil, err
	}
	plain, err := decryptAESCBC(keyBytes, ivBytes, ciphertext, spec.Padding)
	if err != nil {
		return nil, err
	}
	value, err := decodePlaintext(plain, spec.OutputFormat)
	if err != nil {
		return nil, err
	}
	out := &response{status: resp.status, headers: resp.headers, body: resp.body, truncated: resp.truncated}
	if spec.Field == "" {
		out.body = value
		return out, nil
	}
	out.body = setFieldPath(resp.body, strings.Split(spec.Field, "."), value)
	return out, nil
}

func extractCiphertext(body any, field string) (string, bool, error) {
	if field == "" {
		text, ok := body.(string)
		if !ok {
			return "", false, failure("SF_UPSTREAM_PROTOCOL", "encrypted response body must be a string", nil)
		}
		return text, true, nil
	}
	cur := body
	for _, part := range strings.Split(field, ".") {
		obj, ok := cur.(map[string]any)
		if !ok {
			return "", false, failure("SF_UPSTREAM_PROTOCOL", "encrypted response envelope must be an object", nil)
		}
		next, exists := obj[part]
		if !exists || next == nil {
			return "", false, nil
		}
		cur = next
	}
	text, ok := cur.(string)
	if !ok {
		return "", false, failure("SF_UPSTREAM_PROTOCOL", "encrypted response field must be a string", nil)
	}
	return text, true, nil
}

func decodeCiphertext(text, encoding string) ([]byte, error) {
	switch encoding {
	case "", "base64":
		cleaned := strings.Map(func(r rune) rune {
			if r == ' ' || r == '\t' || r == '\r' || r == '\n' {
				return -1
			}
			return r
		}, text)
		if rem := len(cleaned) % 4; rem != 0 {
			cleaned += strings.Repeat("=", 4-rem)
		}
		b, err := base64.StdEncoding.DecodeString(cleaned)
		if err != nil {
			return nil, failure("SF_UPSTREAM_PROTOCOL", "encrypted response is not valid base64", nil)
		}
		return b, nil
	case "hex":
		b, err := hex.DecodeString(strings.TrimSpace(text))
		if err != nil {
			return nil, failure("SF_UPSTREAM_PROTOCOL", "encrypted response is not valid hex", nil)
		}
		return b, nil
	default:
		return nil, failure("SF_UPSTREAM_PROTOCOL", "unsupported response decrypt encoding", nil)
	}
}

func normalizeAESKeyIV(algorithm, mode string, key, iv []byte) ([]byte, []byte, error) {
	keyLen, ok := map[string]int{"aes-128-cbc": 16, "aes-192-cbc": 24, "aes-256-cbc": 32}[algorithm]
	if !ok {
		return nil, nil, failure("SF_UPSTREAM_PROTOCOL", "unsupported response decrypt algorithm", nil)
	}
	switch mode {
	case "", "strict":
		if len(key) != keyLen || len(iv) != aes.BlockSize {
			return nil, nil, failure("SF_UPSTREAM_PROTOCOL", "response decrypt key or iv length does not match algorithm", nil)
		}
		return key, iv, nil
	case "openssl":
		if len(key) == 0 || len(iv) == 0 {
			return nil, nil, failure("SF_UPSTREAM_PROTOCOL", "response decrypt key and iv must not be empty", nil)
		}
		return fitBytes(key, keyLen), fitBytes(iv, aes.BlockSize), nil
	default:
		return nil, nil, failure("SF_UPSTREAM_PROTOCOL", "unsupported response decrypt keyMode", nil)
	}
}

// fitBytes mirrors OpenSSL CLI / PHP openssl_decrypt behavior: truncate excess
// bytes or right-pad with zero bytes to the required cipher key/IV width.
func fitBytes(src []byte, size int) []byte {
	out := make([]byte, size)
	copy(out, src)
	return out
}

func decryptAESCBC(key, iv, ciphertext []byte, padding string) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, failure("SF_UPSTREAM_PROTOCOL", "failed to initialize AES cipher", nil)
	}
	plain := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(plain, ciphertext)
	return unpadCBC(plain, padding)
}

func unpadCBC(plain []byte, padding string) ([]byte, error) {
	switch padding {
	case "", "pkcs7":
		if len(plain) == 0 {
			return nil, failure("SF_UPSTREAM_PROTOCOL", "decrypted response payload is empty", nil)
		}
		pad := int(plain[len(plain)-1])
		if pad < 1 || pad > aes.BlockSize || pad > len(plain) {
			return nil, failure("SF_UPSTREAM_PROTOCOL", "decrypted response has invalid PKCS7 padding", nil)
		}
		valid := true
		for _, b := range plain[len(plain)-pad:] {
			if int(b) != pad {
				valid = false
			}
		}
		if !valid {
			return nil, failure("SF_UPSTREAM_PROTOCOL", "decrypted response has invalid PKCS7 padding", nil)
		}
		return plain[:len(plain)-pad], nil
	case "zero":
		return bytes.TrimRight(plain, "\x00"), nil
	default:
		return nil, failure("SF_UPSTREAM_PROTOCOL", "unsupported response decrypt padding", nil)
	}
}

func decodePlaintext(plain []byte, format string) (any, error) {
	switch format {
	case "", "json":
		var decoded any
		if err := json.Unmarshal(plain, &decoded); err != nil {
			return nil, failure("SF_UPSTREAM_PROTOCOL", "decrypted response is not valid JSON", nil)
		}
		return decoded, nil
	case "text":
		if !utf8.Valid(plain) {
			return nil, failure("SF_UPSTREAM_PROTOCOL", "decrypted response is not valid UTF-8 text", nil)
		}
		return string(plain), nil
	default:
		return nil, failure("SF_UPSTREAM_PROTOCOL", "unsupported response decrypt outputFormat", nil)
	}
}

func setFieldPath(body any, parts []string, value any) any {
	obj, ok := body.(map[string]any)
	if !ok || len(parts) == 0 {
		return body
	}
	cloned := make(map[string]any, len(obj))
	for k, v := range obj {
		cloned[k] = v
	}
	if len(parts) == 1 {
		cloned[parts[0]] = value
		return cloned
	}
	cloned[parts[0]] = setFieldPath(obj[parts[0]], parts[1:], value)
	return cloned
}
