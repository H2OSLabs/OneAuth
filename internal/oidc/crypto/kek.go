// Package crypto provides AES-256-GCM encryption keyed by a Key Encryption Key (KEK)
// loaded from the ONEAUTH_PROVIDER_KEK env var. The KEK protects third-party OIDC
// provider client secrets at rest in the database.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
)

const KEKByteLength = 32

// KEK is a wrapped AES-256-GCM cipher used for envelope encryption of small secrets.
type KEK struct {
	gcm cipher.AEAD
}

// NewKEK constructs a KEK from a base64-encoded 32-byte key.
// Returns an error when the input is empty, not valid base64, or not exactly 32 bytes after decoding.
func NewKEK(b64 string) (*KEK, error) {
	if b64 == "" {
		return nil, errors.New("KEK is empty (set ONEAUTH_PROVIDER_KEK)")
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, fmt.Errorf("KEK is not valid base64: %w", err)
	}
	if len(raw) != KEKByteLength {
		return nil, fmt.Errorf("KEK must decode to %d bytes, got %d", KEKByteLength, len(raw))
	}
	block, err := aes.NewCipher(raw)
	if err != nil {
		return nil, fmt.Errorf("aes.NewCipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("cipher.NewGCM: %w", err)
	}
	return &KEK{gcm: gcm}, nil
}

// Encrypt produces ciphertext = nonce || GCM(plaintext). The output is self-contained
// and can be passed to Decrypt without any additional metadata.
func (k *KEK) Encrypt(plaintext []byte) ([]byte, error) {
	nonce := make([]byte, k.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("nonce: %w", err)
	}
	out := make([]byte, 0, len(nonce)+len(plaintext)+k.gcm.Overhead())
	out = append(out, nonce...)
	return k.gcm.Seal(out, nonce, plaintext, nil), nil
}

// Decrypt reverses Encrypt. Returns an error if the input is shorter than the nonce
// size or if the GCM authentication tag does not verify.
func (k *KEK) Decrypt(ciphertext []byte) ([]byte, error) {
	ns := k.gcm.NonceSize()
	if len(ciphertext) < ns {
		return nil, errors.New("ciphertext shorter than nonce")
	}
	nonce, ct := ciphertext[:ns], ciphertext[ns:]
	return k.gcm.Open(nil, nonce, ct, nil)
}

// EncryptedPrefix marks a string value as KEK-encrypted in config storage.
const EncryptedPrefix = "ENC:"

// IsEncrypted reports whether s is a KEK-encrypted value (carries the ENC: prefix).
func IsEncrypted(s string) bool {
	return strings.HasPrefix(s, EncryptedPrefix)
}

// EncryptString encrypts a plaintext string and returns the canonical
// "ENC:<base64-ciphertext>" form for storage in config_json or similar.
func (k *KEK) EncryptString(plain string) (string, error) {
	ct, err := k.Encrypt([]byte(plain))
	if err != nil {
		return "", err
	}
	return EncryptedPrefix + base64.StdEncoding.EncodeToString(ct), nil
}

// DecryptString reverses EncryptString. Returns an error if the prefix is missing
// or the payload is not valid base64 / fails authenticated decryption.
func (k *KEK) DecryptString(s string) (string, error) {
	if !IsEncrypted(s) {
		return "", errors.New("value missing ENC: prefix")
	}
	raw, err := base64.StdEncoding.DecodeString(s[len(EncryptedPrefix):])
	if err != nil {
		return "", fmt.Errorf("decode base64: %w", err)
	}
	pt, err := k.Decrypt(raw)
	if err != nil {
		return "", err
	}
	return string(pt), nil
}
