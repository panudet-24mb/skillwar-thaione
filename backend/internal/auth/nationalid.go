package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"regexp"
)

var thaiIDPattern = regexp.MustCompile(`^\d{13}$`)

// ErrInvalidNationalID is returned for a number that is not 13 digits with a valid checksum.
var ErrInvalidNationalID = errors.New("เลขประจำตัวประชาชนไม่ถูกต้อง")

// ValidThaiID checks the 13-digit Thai national ID checksum.
func ValidThaiID(id string) bool {
	if !thaiIDPattern.MatchString(id) {
		return false
	}
	sum := 0
	for i := 0; i < 12; i++ {
		sum += int(id[i]-'0') * (13 - i)
	}
	return (11-sum%11)%10 == int(id[12]-'0')
}

// MaskThaiID shows only the last 4 digits: x-xxxx-xxxxx-12-3.
func MaskThaiID(id string) string {
	if len(id) != 13 {
		return ""
	}
	return "x-xxxx-xxxxx-" + id[10:12] + "-" + id[12:]
}

// IDVault looks users up by an HMAC of the national ID and keeps an AES-GCM copy
// so forms can be filled. The plain number is never stored.
type IDVault struct {
	macKey []byte
	aead   cipher.AEAD
}

// NewIDVault derives separate HMAC and AES keys from one secret.
func NewIDVault(secret string) (*IDVault, error) {
	if len(secret) < 16 {
		return nil, errors.New("national ID secret must be at least 16 characters")
	}
	derive := func(label string) []byte {
		m := hmac.New(sha256.New, []byte(secret))
		m.Write([]byte(label))
		return m.Sum(nil)
	}
	block, err := aes.NewCipher(derive("thaione/national-id/aes-gcm"))
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &IDVault{macKey: derive("thaione/national-id/hmac"), aead: aead}, nil
}

// Lookup returns the hex HMAC used as the unique lookup key.
func (v *IDVault) Lookup(id string) string {
	m := hmac.New(sha256.New, v.macKey)
	m.Write([]byte(id))
	return hex.EncodeToString(m.Sum(nil))
}

// Seal encrypts the number for storage.
func (v *IDVault) Seal(id string) (string, error) {
	nonce := make([]byte, v.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(v.aead.Seal(nonce, nonce, []byte(id), nil)), nil
}

// Open decrypts a stored number; an empty input gives an empty result.
func (v *IDVault) Open(sealed string) (string, error) {
	if sealed == "" {
		return "", nil
	}
	raw, err := base64.StdEncoding.DecodeString(sealed)
	if err != nil || len(raw) < v.aead.NonceSize() {
		return "", errors.New("bad sealed national ID")
	}
	plain, err := v.aead.Open(nil, raw[:v.aead.NonceSize()], raw[v.aead.NonceSize():], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}
