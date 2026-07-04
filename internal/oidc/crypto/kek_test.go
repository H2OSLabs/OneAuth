package crypto

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
)

func validKEKBase64(t *testing.T) string {
	t.Helper()
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	return base64.StdEncoding.EncodeToString(key)
}

func TestNewKEK_RejectsEmpty(t *testing.T) {
	if _, err := NewKEK(""); err == nil {
		t.Fatal("expected error for empty KEK")
	}
}

func TestNewKEK_RejectsBadBase64(t *testing.T) {
	if _, err := NewKEK("not-base64!!!"); err == nil {
		t.Fatal("expected error for invalid base64")
	}
}

func TestNewKEK_RejectsWrongLength(t *testing.T) {
	short := base64.StdEncoding.EncodeToString([]byte("short"))
	if _, err := NewKEK(short); err == nil {
		t.Fatal("expected error for wrong-length KEK")
	}
}

func TestKEK_EncryptDecryptRoundtrip(t *testing.T) {
	k, err := NewKEK(validKEKBase64(t))
	if err != nil {
		t.Fatalf("NewKEK: %v", err)
	}
	plaintext := []byte("hunter2-secret-value")
	ct, err := k.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	got, err := k.Decrypt(ct)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if !bytes.Equal(got, plaintext) {
		t.Fatalf("roundtrip mismatch: got %q want %q", got, plaintext)
	}
}

func TestKEK_EncryptProducesDifferentCiphertext(t *testing.T) {
	k, _ := NewKEK(validKEKBase64(t))
	plaintext := []byte("same-input")
	a, _ := k.Encrypt(plaintext)
	b, _ := k.Encrypt(plaintext)
	if bytes.Equal(a, b) {
		t.Fatal("two encryptions of same plaintext produced identical ciphertext (nonce reuse)")
	}
}

func TestKEK_DecryptRejectsTampered(t *testing.T) {
	k, _ := NewKEK(validKEKBase64(t))
	ct, _ := k.Encrypt([]byte("original"))
	ct[len(ct)-1] ^= 0x01
	if _, err := k.Decrypt(ct); err == nil {
		t.Fatal("expected decryption to fail on tampered ciphertext")
	}
}

func TestKEK_EncryptStringRoundtrip(t *testing.T) {
	k, _ := NewKEK(validKEKBase64(t))
	plain := "hunter2-secret"
	enc, err := k.EncryptString(plain)
	if err != nil {
		t.Fatalf("EncryptString: %v", err)
	}
	if !strings.HasPrefix(enc, "ENC:") {
		t.Fatalf("expected ENC: prefix, got %q", enc)
	}
	got, err := k.DecryptString(enc)
	if err != nil {
		t.Fatalf("DecryptString: %v", err)
	}
	if got != plain {
		t.Fatalf("roundtrip mismatch: got %q want %q", got, plain)
	}
}

func TestKEK_DecryptString_RejectsMissingPrefix(t *testing.T) {
	k, _ := NewKEK(validKEKBase64(t))
	if _, err := k.DecryptString("plain-no-prefix"); err == nil {
		t.Fatal("expected error for value without ENC: prefix")
	}
}

func TestKEK_DecryptString_RejectsBadBase64(t *testing.T) {
	k, _ := NewKEK(validKEKBase64(t))
	if _, err := k.DecryptString("ENC:not!base64"); err == nil {
		t.Fatal("expected error for invalid base64 payload")
	}
}

func TestKEK_IsEncrypted(t *testing.T) {
	if !IsEncrypted("ENC:abc") {
		t.Fatal("expected true for ENC: prefix")
	}
	if IsEncrypted("plain") {
		t.Fatal("expected false for plain string")
	}
}
