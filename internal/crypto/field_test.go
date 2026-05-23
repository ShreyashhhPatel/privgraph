package crypto

import (
	"bytes"
	"testing"
)

func TestFieldEncryptor_RoundTrip(t *testing.T) {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	enc, err := NewFieldEncryptor(key)
	if err != nil {
		t.Fatalf("new: %v", err)
	}

	plain := []byte(`{"bp":120,"conditions":["hypertension"]}`)
	ct, err := enc.Encrypt(plain)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	if ct == "" {
		t.Fatal("ciphertext is empty")
	}

	got, err := enc.Decrypt(ct)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("round-trip mismatch: got %q, want %q", got, plain)
	}
}

func TestFieldEncryptor_BadKeyLength(t *testing.T) {
	if _, err := NewFieldEncryptor(make([]byte, 16)); err == nil {
		t.Fatal("expected error for 16-byte key (we require AES-256)")
	}
}

func TestFieldEncryptor_DifferentNonces(t *testing.T) {
	key := make([]byte, 32)
	enc, _ := NewFieldEncryptor(key)
	a, _ := enc.Encrypt([]byte("same input"))
	b, _ := enc.Encrypt([]byte("same input"))
	if a == b {
		t.Fatal("two encryptions of the same plaintext produced identical ciphertext (nonce reuse)")
	}
}
