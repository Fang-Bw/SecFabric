// Package secret owns authenticated credential encryption and runtime references.
package secret

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

type Keyring struct {
	aead cipher.AEAD
	id   string
}

func New(key []byte) (*Keyring, error) {
	if len(key) != 32 {
		return nil, errors.New("master key must be base64-encoded 32 bytes")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, errors.New("initialize credential encryption failed")
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, errors.New("initialize credential encryption failed")
	}
	hash := sha256.Sum256(key)
	return &Keyring{aead: aead, id: hex.EncodeToString(hash[:8])}, nil
}
func (k *Keyring) ID() string { return k.id }
func (k *Keyring) Seal(plain []byte, purpose string) ([]byte, error) {
	nonce := make([]byte, k.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, errors.New("generate credential nonce failed")
	}
	header := []byte("sf1:" + k.id + ":")
	out := append(append([]byte{}, header...), nonce...)
	return k.aead.Seal(out, nonce, plain, append(header, []byte(purpose)...)), nil
}
func (k *Keyring) Open(data []byte, purpose string) ([]byte, error) {
	header := "sf1:" + k.id + ":"
	start := len(header)
	end := start + k.aead.NonceSize()
	if len(data) < end+k.aead.Overhead() || string(data[:start]) != header {
		return nil, errors.New("credential ciphertext or key is invalid")
	}
	plain, err := k.aead.Open(nil, data[start:end], data[end:], []byte(header+purpose))
	if err != nil {
		return nil, errors.New("credential authentication failed")
	}
	return plain, nil
}
func Load(dataDir string, warn func(string)) (*Keyring, error) {
	if value := os.Getenv("SF_MASTER_KEY"); value != "" {
		return decode(value)
	}
	if path := os.Getenv("SF_MASTER_KEY_FILE"); path != "" {
		return loadFile(path)
	}
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return nil, errors.New("create key directory failed")
	}
	path := filepath.Join(dataDir, "master.key")
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		if err := generate(path); err != nil {
			return nil, err
		}
	}
	key, err := loadFile(path)
	if err == nil && warn != nil {
		warn("Using a local master key; 生产环境请使用外部密钥 / use an external key in production")
	}
	return key, err
}
func decode(value string) (*Keyring, error) {
	key, err := base64.StdEncoding.Strict().DecodeString(strings.TrimSpace(value))
	if err != nil {
		return nil, errors.New("master key must be base64-encoded 32 bytes")
	}
	return New(key)
}
func loadFile(path string) (*Keyring, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 {
		return nil, errors.New("master key file must be a regular file with mode 0600")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.New("read master key file failed")
	}
	return decode(string(data))
}
func generate(path string) error {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return errors.New("generate master key failed")
	}
	// Publish a complete file atomically, including concurrent first starts.
	f, err := os.CreateTemp(filepath.Dir(path), "master-key-")
	if err != nil {
		return errors.New("create master key failed")
	}
	defer os.Remove(f.Name())
	_, writeErr := f.WriteString(base64.StdEncoding.EncodeToString(key) + "\n")
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		return errors.New("write master key failed")
	}
	if err = os.Link(f.Name(), path); err != nil && !errors.Is(err, os.ErrExist) {
		return errors.New("publish master key failed")
	}
	return nil
}
