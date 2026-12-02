package expr

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1" // Device protocol compatibility; only used when requested.
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"hash"
	"strings"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/common/types"
	"github.com/google/cel-go/common/types/ref"
)

const (
	maxRSAPEMBytes       = 16 * 1024
	maxRSAPlaintextBytes = 1024
	minRSAKeyBits        = 2048
	maxRSAKeyBits        = 8192
)

func rsaOAEPFunction() cel.EnvOption {
	return cel.Function("rsaOAEPEncryptBase64", cel.Overload("sf_rsaOAEPEncryptBase64",
		[]*cel.Type{cel.StringType, cel.StringType, cel.StringType}, cel.StringType,
		cel.FunctionBinding(func(args ...ref.Val) ref.Val {
			ciphertext, err := rsaOAEPEncrypt(string(args[0].(types.String)), string(args[1].(types.String)), string(args[2].(types.String)))
			if err != nil {
				// Parsing, hashing and encryption errors must never include inputs.
				return types.NewErr("rsaOAEPEncryptBase64: invalid input")
			}
			return types.String(base64.StdEncoding.EncodeToString(ciphertext))
		})))
}

func rsaOAEPEncrypt(publicPEM, plaintext, algorithm string) ([]byte, error) {
	if len(publicPEM) > maxRSAPEMBytes || len(plaintext) > maxRSAPlaintextBytes {
		return nil, fmt.Errorf("RSA input exceeds size limit")
	}
	digest, err := rsaOAEPHash(algorithm)
	if err != nil {
		return nil, err
	}
	publicKey, err := parseRSAPublicKey(publicPEM)
	if err != nil {
		return nil, err
	}
	if len(plaintext) > publicKey.Size()-2*digest.Size()-2 {
		return nil, fmt.Errorf("RSA plaintext exceeds OAEP capacity")
	}
	return rsa.EncryptOAEP(digest, rand.Reader, publicKey, []byte(plaintext), nil)
}

// PKCS#1 v1.5 is provided solely for devices whose login protocol requires it.
func rsaPKCS1Function() cel.EnvOption {
	return cel.Function("rsaPKCS1v15EncryptBase64", cel.Overload("sf_rsaPKCS1v15EncryptBase64",
		[]*cel.Type{cel.StringType, cel.StringType}, cel.StringType,
		cel.BinaryBinding(func(key, text ref.Val) ref.Val {
			ciphertext, err := rsaPKCS1Encrypt(string(key.(types.String)), string(text.(types.String)))
			if err != nil {
				return types.NewErr("rsaPKCS1v15EncryptBase64: invalid input")
			}
			return types.String(base64.StdEncoding.EncodeToString(ciphertext))
		})))
}

func rsaPKCS1Encrypt(publicPEM, plaintext string) ([]byte, error) {
	if len(publicPEM) > maxRSAPEMBytes || len(plaintext) > maxRSAPlaintextBytes {
		return nil, fmt.Errorf("RSA input exceeds size limit")
	}
	key, err := parseRSAPublicKey(publicPEM)
	if err != nil {
		return nil, err
	}
	if len(plaintext) > key.Size()-11 {
		return nil, fmt.Errorf("RSA plaintext exceeds PKCS1 capacity")
	}
	return rsa.EncryptPKCS1v15(rand.Reader, key, []byte(plaintext))
}

func rsaOAEPHash(algorithm string) (hash.Hash, error) {
	switch algorithm {
	case "sha1":
		return sha1.New(), nil
	case "sha256":
		return sha256.New(), nil
	default:
		return nil, fmt.Errorf("unsupported RSA OAEP hash")
	}
}

func parseRSAPublicKey(publicPEM string) (*rsa.PublicKey, error) {
	publicPEM = strings.TrimSpace(publicPEM)
	if !strings.HasPrefix(publicPEM, "-----BEGIN PUBLIC KEY-----") && !strings.HasPrefix(publicPEM, "-----BEGIN RSA PUBLIC KEY-----") {
		return nil, fmt.Errorf("invalid RSA public key PEM")
	}
	block, rest := pem.Decode([]byte(publicPEM))
	if block == nil || len(block.Headers) != 0 || len(strings.TrimSpace(string(rest))) != 0 {
		return nil, fmt.Errorf("invalid RSA public key PEM")
	}
	publicKey, err := parseRSAPublicDER(block)
	if err != nil {
		return nil, err
	}
	bits := publicKey.N.BitLen()
	if bits < minRSAKeyBits || bits > maxRSAKeyBits || publicKey.E < 3 || publicKey.E > 65537 || publicKey.E%2 == 0 {
		return nil, fmt.Errorf("RSA public key exceeds supported bounds")
	}
	return publicKey, nil
}

func parseRSAPublicDER(block *pem.Block) (*rsa.PublicKey, error) {
	if block.Type == "RSA PUBLIC KEY" {
		return x509.ParsePKCS1PublicKey(block.Bytes)
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	publicKey, ok := parsed.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("public key must be RSA")
	}
	return publicKey, nil
}
