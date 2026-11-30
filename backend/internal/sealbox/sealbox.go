// Package sealbox encrypts personal data at rest with AES-256-GCM
// (kiosk journey drafts hold names, national ID numbers and phones).
package sealbox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
)

// Box seals and opens byte slices. The output is nonce || ciphertext.
type Box struct {
	aead cipher.AEAD
}

// New builds a Box from a 64-character hex key (32 bytes).
func New(hexKey string) (*Box, error) {
	key, err := hex.DecodeString(hexKey)
	if err != nil || len(key) != 32 {
		return nil, errors.New("KIOSK_DATA_KEY must be 64 hex characters (32 bytes), e.g. `openssl rand -hex 32`")
	}
	return fromKey(key)
}

// Derive builds a Box from another secret. Used only when KIOSK_DATA_KEY is not set,
// so local development works; production must set its own key.
func Derive(secret string) (*Box, error) {
	sum := sha256.Sum256([]byte("thaione-kiosk-data-v1:" + secret))
	return fromKey(sum[:])
}

func fromKey(key []byte) (*Box, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Box{aead: aead}, nil
}

// Seal encrypts plain with a random nonce. aad binds the ciphertext to its row.
func (b *Box) Seal(plain, aad []byte) ([]byte, error) {
	nonce := make([]byte, b.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("nonce: %w", err)
	}
	return b.aead.Seal(nonce, nonce, plain, aad), nil
}

// Open decrypts data produced by Seal with the same aad.
func (b *Box) Open(sealed, aad []byte) ([]byte, error) {
	n := b.aead.NonceSize()
	if len(sealed) < n {
		return nil, errors.New("sealed data too short")
	}
	plain, err := b.aead.Open(nil, sealed[:n], sealed[n:], aad)
	if err != nil {
		return nil, errors.New("cannot decrypt sealed data")
	}
	return plain, nil
}
