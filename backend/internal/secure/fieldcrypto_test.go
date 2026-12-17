package secure

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func testKey(t *testing.T) []byte {
	t.Helper()
	key, err := LoadMasterKey(base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef")))
	if err != nil {
		t.Fatalf("load key: %v", err)
	}
	return key
}

func TestFieldCipherRoundTrip(t *testing.T) {
	cipher, err := NewFieldCipher(testKey(t))
	if err != nil {
		t.Fatalf("new cipher: %v", err)
	}
	first, err := cipher.Encrypt("0123456789")
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	second, err := cipher.Encrypt("0123456789")
	if err != nil {
		t.Fatalf("encrypt again: %v", err)
	}
	if bytes.Contains(first, []byte("0123456789")) {
		t.Fatalf("ciphertext contains plaintext")
	}
	if bytes.Equal(first, second) {
		t.Fatalf("encryption must use a fresh nonce")
	}
	for _, ct := range [][]byte{first, second} {
		plain, err := cipher.Decrypt(ct)
		if err != nil || plain != "0123456789" {
			t.Fatalf("decrypt = %q, err=%v", plain, err)
		}
	}
}

func TestFieldCipherFingerprint(t *testing.T) {
	cipher, err := NewFieldCipher(testKey(t))
	if err != nil {
		t.Fatalf("new cipher: %v", err)
	}
	a := cipher.Fingerprint("company-a", "0123456789")
	b := cipher.Fingerprint("company-a", "0123456789")
	c := cipher.Fingerprint("company-b", "0123456789")
	if !bytes.Equal(a, b) {
		t.Fatalf("fingerprint must be deterministic")
	}
	if bytes.Equal(a, c) {
		t.Fatalf("fingerprint must be scoped to company")
	}
	if bytes.Contains(a, []byte("0123456789")) {
		t.Fatalf("fingerprint must not contain plaintext")
	}
}

func TestMasterKeyValidation(t *testing.T) {
	if _, err := LoadMasterKey("not-base64!!"); err == nil {
		t.Fatalf("expected invalid base64 error")
	}
	if _, err := LoadMasterKey(base64.StdEncoding.EncodeToString([]byte("short"))); err == nil {
		t.Fatalf("expected wrong length error")
	}
	if _, err := MasterKey("", "secret", true); err == nil {
		t.Fatalf("expected production missing key error")
	}
	dev, err := MasterKey("", "secret", false)
	if err != nil || len(dev) != 32 {
		t.Fatalf("dev fallback key = %d bytes, err=%v", len(dev), err)
	}
}
