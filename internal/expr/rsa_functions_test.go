package expr

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"hash"
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRSAOAEPEncryptRoundTripsBothHashesAndPEMEncodings(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	pkix, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	require.NoError(t, err)
	for _, block := range []pem.Block{
		{Type: "PUBLIC KEY", Bytes: pkix},
		{Type: "RSA PUBLIC KEY", Bytes: x509.MarshalPKCS1PublicKey(&privateKey.PublicKey)},
	} {
		t.Run(block.Type, func(t *testing.T) {
			checkRSAOAEPHashes(t, privateKey, string(pem.EncodeToMemory(&block)))
		})
	}
}

func checkRSAOAEPHashes(t *testing.T, privateKey *rsa.PrivateKey, publicKey string) {
	t.Helper()
	for _, tc := range []struct {
		name string
		hash func() hash.Hash
	}{{"sha1", sha1.New}, {"sha256", sha256.New}} {
		t.Run(tc.name, func(t *testing.T) {
			program, err := fixedEngine().Compile(Authentication, `rsaOAEPEncryptBase64(auth.pubkey, secret.password, config.hash)`)
			require.NoError(t, err)
			for _, plaintext := range []string{"", "FAKE-password-中文", strings.Repeat("x", privateKey.Size()-2*tc.hash().Size()-2)} {
				ciphertext := evaluateRSA(t, program, publicKey, plaintext, tc.name)
				decoded, err := rsa.DecryptOAEP(tc.hash(), rand.Reader, privateKey, ciphertext, nil)
				require.NoError(t, err)
				require.Equal(t, plaintext, string(decoded))
			}
			first := evaluateRSA(t, program, publicKey, "FAKE-password", tc.name)
			second := evaluateRSA(t, program, publicKey, "FAKE-password", tc.name)
			require.NotEqual(t, first, second, "OAEP must use fresh randomness")
		})
	}
}

func evaluateRSA(t *testing.T, program *Program, publicKey, plaintext, algorithm string) []byte {
	t.Helper()
	value, err := program.Eval(context.Background(), rsaValues(publicKey, plaintext, algorithm))
	require.NoError(t, err)
	encoded, ok := value.(string)
	require.True(t, ok)
	ciphertext, err := base64.StdEncoding.DecodeString(encoded)
	require.NoError(t, err)
	return ciphertext
}

func rsaValues(publicKey, plaintext, algorithm string) map[string]any {
	return map[string]any{
		"auth": map[string]any{"pubkey": publicKey}, "secret": map[string]any{"password": plaintext},
		"config": map[string]any{"hash": algorithm},
	}
}

func TestRSAOAEPRejectsInvalidAndUnboundedInputWithoutLeakingSecrets(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	pkix, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	require.NoError(t, err)
	publicKey := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pkix}))
	ecdsaKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	ecdsaPKIX, err := x509.MarshalPKIXPublicKey(&ecdsaKey.PublicKey)
	require.NoError(t, err)
	for _, tc := range []struct {
		name, key, plaintext, algorithm string
	}{
		{"malformed_pem", "FAKE-PRIVATE-PASSWORD", "FAKE-password", "sha256"},
		{"invalid_der", string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: []byte("FAKE-PRIVATE-PASSWORD")})), "FAKE-password", "sha256"},
		{"private_key", string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(privateKey)})), "FAKE-password", "sha256"},
		{"non_rsa", string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: ecdsaPKIX})), "FAKE-password", "sha256"},
		{"multiple_blocks", publicKey + publicKey, "FAKE-password", "sha256"},
		{"leading_junk", "FAKE-PRIVATE-PASSWORD\n" + publicKey, "FAKE-password", "sha256"},
		{"trailing_junk", publicKey + "FAKE-PRIVATE-PASSWORD", "FAKE-password", "sha256"},
		{"oversized_pem", strings.Repeat("FAKE-PRIVATE-PASSWORD", 1024), "FAKE-password", "sha256"},
		{"small_modulus", rsaPublicPEM(1024, 65537), "FAKE-password", "sha256"},
		{"large_modulus", rsaPublicPEM(8193, 65537), "FAKE-password", "sha256"},
		{"even_exponent", rsaPublicPEM(2048, 4), "FAKE-password", "sha256"},
		{"large_exponent", rsaPublicPEM(2048, 65539), "FAKE-password", "sha256"},
		{"unknown_hash", publicKey, "FAKE-password", "FAKE-PRIVATE-HASH"},
		{"uppercase_hash", publicKey, "FAKE-password", "SHA256"},
		{"oversized_plaintext", publicKey, strings.Repeat("FAKE-password", 100), "sha256"},
		{"sha1_capacity", publicKey, strings.Repeat("x", 215), "sha1"},
		{"sha256_capacity", publicKey, strings.Repeat("x", 191), "sha256"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program, err := fixedEngine().Compile(Authentication, `rsaOAEPEncryptBase64(auth.pubkey, secret.password, config.hash)`)
			require.NoError(t, err)
			_, err = program.Eval(context.Background(), rsaValues(tc.key, tc.plaintext, tc.algorithm))
			require.ErrorContains(t, err, "SF_EXPR_EVAL")
			require.ErrorContains(t, err, "rsaOAEPEncryptBase64")
			require.NotContains(t, err.Error(), "FAKE-")
			require.NotContains(t, err.Error(), tc.key)
			require.NotContains(t, err.Error(), tc.plaintext)
		})
	}
}

func rsaPublicPEM(bits, exponent int) string {
	modulus := new(big.Int).Lsh(big.NewInt(1), uint(bits-1))
	modulus.Add(modulus, big.NewInt(1))
	publicKey := &rsa.PublicKey{N: modulus, E: exponent}
	return string(pem.EncodeToMemory(&pem.Block{Type: "RSA PUBLIC KEY", Bytes: x509.MarshalPKCS1PublicKey(publicKey)}))
}

func TestRSAOAEPStaticCostRejectsKnownOverBudgetWork(t *testing.T) {
	e := New(Options{CostLimit: 150_000})
	call := `rsaOAEPEncryptBase64(auth.pubkey, secret.password, 'sha256')`
	_, err := e.Compile(Authentication, `[`+call+`, `+call+`]`)
	require.ErrorContains(t, err, "SF_EXPR_LIMIT")
	_, err = e.Compile(Authentication, call)
	require.NoError(t, err, "one RSA operation fits this cost budget")
}

func TestRSAOAEPDynamicCostStopsRepeatedEncryption(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	publicKey := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PUBLIC KEY", Bytes: x509.MarshalPKCS1PublicKey(&privateKey.PublicKey)}))
	e := New(Options{CostLimit: 150_000})
	program, err := e.Compile(Authentication, `config.passwords.map(password, rsaOAEPEncryptBase64(auth.pubkey, password, 'sha256'))`)
	require.NoError(t, err)
	values := map[string]any{"auth": map[string]any{"pubkey": publicKey}, "config": map[string]any{"passwords": []string{"FAKE-password"}}}
	got, err := program.Eval(context.Background(), values)
	require.NoError(t, err)
	require.Len(t, got, 1)
	values["config"] = map[string]any{"passwords": []string{"FAKE-password", "FAKE-password"}}
	_, err = program.Eval(context.Background(), values)
	require.ErrorContains(t, err, "SF_EXPR_LIMIT")
}
