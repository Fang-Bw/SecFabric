package expr

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSHA1DeviceAuthenticationVector(t *testing.T) {
	p, err := fixedEngine().Compile(Signature, `sha1Hex('abc')`)
	require.NoError(t, err)
	v, err := p.Eval(context.Background(), nil)
	require.NoError(t, err)
	require.Equal(t, "a9993e364706816aba3e25717850c26c9cd0d89d", v)
}

func TestRSAPKCS1DeviceAuthenticationBoundsAndRandomness(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	public := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PUBLIC KEY", Bytes: x509.MarshalPKCS1PublicKey(&key.PublicKey)}))
	p, err := fixedEngine().Compile(Authentication, `rsaPKCS1v15EncryptBase64(auth.pubkey, secret.password)`)
	require.NoError(t, err)
	for _, text := range []string{"", "FAKE-password-中文", strings.Repeat("x", 245)} {
		cipher := evaluateRSA(t, p, public, text, "")
		plain, err := rsa.DecryptPKCS1v15(rand.Reader, key, cipher)
		require.NoError(t, err)
		require.Equal(t, text, string(plain))
	}
	require.NotEqual(t, evaluateRSA(t, p, public, "FAKE-password", ""), evaluateRSA(t, p, public, "FAKE-password", ""))
	for _, values := range []map[string]any{
		rsaValues("FAKE-invalid-key", "FAKE-password", ""),
		rsaValues(public, strings.Repeat("x", 246), ""),
		rsaValues(rsaPublicPEM(1024, 65537), "FAKE-password", ""),
		rsaValues(public+public, "FAKE-password", ""),
	} {
		_, err := p.Eval(context.Background(), values)
		require.ErrorContains(t, err, "invalid input")
		require.NotContains(t, err.Error(), "FAKE-")
	}
	e := New(Options{CostLimit: 150_000})
	call := `rsaPKCS1v15EncryptBase64(auth.pubkey, secret.password)`
	_, err = e.Compile(Authentication, `[`+call+`, `+call+`]`)
	require.ErrorContains(t, err, "SF_EXPR_LIMIT")
	p, err = e.Compile(Authentication, `config.passwords.map(password, rsaPKCS1v15EncryptBase64(auth.pubkey, password))`)
	require.NoError(t, err)
	_, err = p.Eval(context.Background(), map[string]any{"auth": map[string]any{"pubkey": public}, "config": map[string]any{"passwords": []string{"FAKE-one", "FAKE-two"}}})
	require.ErrorContains(t, err, "SF_EXPR_LIMIT")
}
