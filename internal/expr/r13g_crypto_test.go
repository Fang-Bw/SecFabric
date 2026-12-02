package expr

import (
	"context"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// RFC 2202 case 1, and OpenSSL-generated CBC fixtures with visibly fake material.
func TestR13gCryptoGoldenVectors(t *testing.T) {
	for _, tc := range []struct{ source, expected string }{
		{`hmacMD5Hex(secret.key, 'Hi There')`, "9294727a3638bb1c13f48ef8158bfc9d"},
		{`hmacMD5Base64(secret.key, 'Hi There')`, "kpRyejY4uxwT9I74FYv8nQ=="},
	} {
		p, err := fixedEngine().Compile(Authentication, tc.source)
		require.NoError(t, err)
		got, err := p.Eval(context.Background(), map[string]any{"secret": map[string]any{"key": strings.Repeat("\x0b", 16)}})
		require.NoError(t, err)
		require.Equal(t, tc.expected, got)
	}
	for _, tc := range []struct{ plaintext, padding, hex, base64 string }{
		{"", "pkcs7", "0513d018b055e1f623a3a7f48b7fdabc", "BRPQGLBV4fYjo6f0i3/avA=="},
		{"abc", "pkcs7", "619dc35c4f8aedaf81642342529385e7", "YZ3DXE+K7a+BZCNCUpOF5w=="},
		{"abc", "zero", "105afaa17e41d0c82b1a238f2cf652c7", "EFr6oX5B0MgrGiOPLPZSxw=="},
		{"1234567890abcdef", "pkcs7", "76a1bdbd550c63f242bafe51ed6a607c7d0ac0272b1e83f493f6105857d27638", "dqG9vVUMY/JCuv5R7WpgfH0KwCcrHoP0k/YQWFfSdjg="},
		{"1234567890abcdef", "zero", "76a1bdbd550c63f242bafe51ed6a607c", "dqG9vVUMY/JCuv5R7WpgfA=="},
		{"", "zero", "", ""},
	} {
		for _, format := range []string{"Hex", "Base64"} {
			p, err := fixedEngine().Compile(Authentication, `aesCBCEncrypt`+format+`(secret.key, auth.iv, secret.password, '`+tc.padding+`')`)
			require.NoError(t, err)
			got, err := p.Eval(context.Background(), aesValues("FAKE-AES-KEY-001", "FAKE-AES-IV-0001", tc.plaintext))
			require.NoError(t, err)
			expected := tc.hex
			if format == "Base64" {
				expected = tc.base64
			}
			require.Equal(t, expected, got)
		}
	}
	p, err := fixedEngine().Compile(Authentication, `aesCBCEncryptHex(secret['key'], auth['iv'], secret.password)`)
	require.NoError(t, err)
	got, err := p.Eval(context.Background(), aesValues("FAKE-AES-KEY-001", "FAKE-AES-IV-0001", "abc"))
	require.NoError(t, err)
	require.Equal(t, "619dc35c4f8aedaf81642342529385e7", got)
}

func aesValues(key, iv, plaintext string) map[string]any {
	return map[string]any{"secret": map[string]any{"key": key, "password": plaintext}, "auth": map[string]any{"iv": iv}}
}

// NIST SP 800-38A F.2 first-block examples establish 128/192/256-bit key support.
func TestR13gAESNISTKeySizes(t *testing.T) {
	decode := func(s string) string { b, err := hex.DecodeString(s); require.NoError(t, err); return string(b) }
	p, err := fixedEngine().Compile(Authentication, `aesCBCEncryptHex(secret.key, auth.iv, secret.password, 'zero')`)
	require.NoError(t, err)
	for _, tc := range []struct{ key, want string }{
		{"2b7e151628aed2a6abf7158809cf4f3c", "7649abac8119b246cee98e9b12e9197d"},
		{"8e73b0f7da0e6452c810f32b809079e562f8ead2522c6b7b", "4f021db243bc633d7178183a9fa071e8"},
		{"603deb1015ca71be2b73aef0857d77811f352c073b6108d72d9810a30914dff4", "f58c4c04d6e5f1ba779eabfb5f7bfbd6"},
	} {
		got, err := p.Eval(context.Background(), aesValues(decode(tc.key), decode("000102030405060708090a0b0c0d0e0f"), decode("6bc1bee22e409f96e93d7e117393172a")))
		require.NoError(t, err)
		require.Equal(t, tc.want, got)
	}
}

func TestR13gAESRestrictsCredentialSources(t *testing.T) {
	for _, source := range []string{
		`aesCBCEncryptHex('FAKE-AES-KEY-001', auth.iv, 'abc')`,
		`aesCBCEncryptHex(secret.key, 'FAKE-AES-IV-0001', 'abc')`,
		`aesCBCEncryptHex(config.key, auth.iv, 'abc')`,
		`aesCBCEncryptHex(secret.key, input.iv, 'abc')`,
		`aesCBCEncryptHex(secret[config.key], auth.iv, 'abc')`,
		`aesCBCEncryptHex(secret.key + '', auth.iv, 'abc')`,
		`aesCBCEncryptHex(secret, auth.iv, 'abc')`,
		`input.keys.map(secret, aesCBCEncryptHex(secret.key, auth.iv, 'abc'))`,
		`input.keys.map(auth, aesCBCEncryptHex(secret.key, auth.iv, 'abc'))`,
	} {
		_, err := fixedEngine().Compile(Request, source)
		require.ErrorContains(t, err, "key and iv must reference secret or auth fields", source)
	}
}

func TestR13gAESBoundsErrorsAndCosts(t *testing.T) {
	p, err := fixedEngine().Compile(Authentication, `aesCBCEncryptHex(secret.key, auth.iv, secret.password, config.padding)`)
	require.NoError(t, err)
	for _, tc := range []struct{ key, iv, plaintext, padding string }{
		{"FAKE-bad-key", "FAKE-AES-IV-0001", "abc", "pkcs7"},
		{"FAKE-AES-KEY-001", "FAKE-bad-iv", "abc", "pkcs7"},
		{"FAKE-AES-KEY-001", "FAKE-AES-IV-0001", strings.Repeat("x", 65537), "pkcs7"},
		{"FAKE-AES-KEY-001", "FAKE-AES-IV-0001", "abc", "FAKE-padding"},
	} {
		values := aesValues(tc.key, tc.iv, tc.plaintext)
		values["config"] = map[string]any{"padding": tc.padding}
		_, err := p.Eval(context.Background(), values)
		require.ErrorContains(t, err, "invalid input")
		require.NotContains(t, err.Error(), "FAKE-")
	}
	e := New(Options{CostLimit: 15000})
	call := `aesCBCEncryptHex(secret.key, auth.iv, secret.password)`
	_, err = e.Compile(Authentication, `[`+call+`,`+call+`]`)
	require.ErrorContains(t, err, "SF_EXPR_LIMIT")
	p, err = e.Compile(Authentication, `config.passwords.map(password, aesCBCEncryptHex(secret.key, auth.iv, password))`)
	require.NoError(t, err)
	values := aesValues("FAKE-AES-KEY-001", "FAKE-AES-IV-0001", "")
	values["config"] = map[string]any{"passwords": []string{"one", "two"}}
	_, err = p.Eval(context.Background(), values)
	require.ErrorContains(t, err, "SF_EXPR_LIMIT")
}

func TestR13gAESZeroPaddingEmptyResultCost(t *testing.T) {
	e := New(Options{CostLimit: 10020})
	p, err := e.Compile(Authentication, `aesCBCEncryptHex(secret.key, auth.iv, secret.password, 'zero').contains('x')`)
	require.NoError(t, err, "empty zero-padded ciphertext must not inherit RSA minimum size")
	got, err := p.Eval(context.Background(), aesValues("FAKE-AES-KEY-001", "FAKE-AES-IV-0001", ""))
	require.NoError(t, err)
	require.Equal(t, false, got)
}
