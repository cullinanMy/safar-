package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
)

// FileCipher encrypts stored documents (driver licences, passports) with AES-256-GCM so a
// database dump or backup does not expose them. The key lives only in the server's env.
type FileCipher struct {
	aead cipher.AEAD
}

var ErrBadKey = errors.New("filecrypt: key must be 32 bytes (64 hex chars)")

// NewFileCipher takes a 64-character hex key (32 bytes). Generate one with `openssl rand -hex 32`.
func NewFileCipher(hexKey string) (*FileCipher, error) {
	key, err := hex.DecodeString(hexKey)
	if err != nil || len(key) != 32 {
		return nil, ErrBadKey
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &FileCipher{aead: aead}, nil
}

// Seal returns nonce || ciphertext || tag.
func (c *FileCipher) Seal(plain []byte) ([]byte, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return c.aead.Seal(nonce, nonce, plain, nil), nil
}

// Open reverses Seal; a wrong key or a tampered blob fails.
func (c *FileCipher) Open(sealed []byte) ([]byte, error) {
	n := c.aead.NonceSize()
	if len(sealed) < n+c.aead.Overhead() {
		return nil, fmt.Errorf("filecrypt: blob too short")
	}
	return c.aead.Open(nil, sealed[:n], sealed[n:], nil)
}
