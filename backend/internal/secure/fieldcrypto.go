// Package secure provides authenticated field encryption and keyed fingerprints
// for sensitive data such as farmer bank account numbers.
package secure

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
)

const masterKeySize = 32

// LoadMasterKey decodes a base64-encoded 32-byte master key.
func LoadMasterKey(encoded string) ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return nil, fmt.Errorf("decode field encryption key: %w", err)
	}
	if len(key) != masterKeySize {
		return nil, fmt.Errorf("field encryption key must decode to %d bytes", masterKeySize)
	}
	return key, nil
}

// MasterKey returns the configured master key. In non-production environments a
// missing key is derived from the JWT secret so local development works.
func MasterKey(encoded, jwtSecret string, production bool) ([]byte, error) {
	if strings.TrimSpace(encoded) != "" {
		return LoadMasterKey(encoded)
	}
	if production {
		return nil, errors.New("FIELD_ENCRYPTION_KEY is required in production")
	}
	sum := sha256.Sum256([]byte("fpay-dev-field-key:" + jwtSecret))
	return sum[:], nil
}

// FieldCipher encrypts sensitive fields with AES-256-GCM and computes keyed fingerprints.
type FieldCipher struct {
	aead   cipher.AEAD
	macKey []byte
}

// NewFieldCipher derives separate encryption and fingerprint keys from master.
func NewFieldCipher(master []byte) (*FieldCipher, error) {
	if len(master) != masterKeySize {
		return nil, fmt.Errorf("master key must be %d bytes", masterKeySize)
	}
	encKey := derive(master, "fpay:field:enc:v1")
	macKey := derive(master, "fpay:field:mac:v1")
	block, err := aes.NewCipher(encKey)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &FieldCipher{aead: aead, macKey: macKey}, nil
}

func derive(master []byte, label string) []byte {
	mac := hmac.New(sha256.New, master)
	mac.Write([]byte(label))
	return mac.Sum(nil)
}

// Encrypt returns nonce || ciphertext for plaintext. A new random nonce is used each call.
func (c *FieldCipher) Encrypt(plaintext string) ([]byte, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("generate nonce: %w", err)
	}
	return c.aead.Seal(nonce, nonce, []byte(plaintext), nil), nil
}

// Decrypt opens data produced by Encrypt.
func (c *FieldCipher) Decrypt(data []byte) (string, error) {
	ns := c.aead.NonceSize()
	if len(data) < ns {
		return "", errors.New("ciphertext too short")
	}
	plain, err := c.aead.Open(nil, data[:ns], data[ns:], nil)
	if err != nil {
		return "", fmt.Errorf("decrypt field: %w", err)
	}
	return string(plain), nil
}

// Fingerprint returns a keyed HMAC for matching values inside one company.
func (c *FieldCipher) Fingerprint(companyID, value string) []byte {
	mac := hmac.New(sha256.New, c.macKey)
	mac.Write([]byte(companyID))
	mac.Write([]byte{0})
	mac.Write([]byte(value))
	return mac.Sum(nil)
}
