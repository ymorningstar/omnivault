package crypto

import (
	"crypto/rand"
	"errors"
	"io"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"
)

const (
	SaltSize   = 16
	NonceSize  = chacha20poly1305.NonceSizeX
	KeySize    = 32
	DefaultKDF = 3 // 2^time*64MiB with 1 thread, balanced for a local vault
)

var ErrAuth = errors.New("vault authentication failed")

// DeriveKey uses Argon2id and the vault's fixed parameters. The caller stores the salt.
func DeriveKey(passphrase string, salt []byte) ([]byte, error) {
	if len(salt) != SaltSize {
		return nil, errors.New("salt must be 16 bytes")
	}
	return argon2.IDKey([]byte(passphrase), salt, DefaultKDF, 64*1024, 1, KeySize), nil
}

func NewSalt() ([]byte, error) {
	salt := make([]byte, SaltSize)
	_, err := io.ReadFull(rand.Reader, salt)
	return salt, err
}

func Encrypt(key, plaintext []byte) ([]byte, error) {
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, NonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return aead.Seal(nonce, nonce, plaintext, nil), nil
}

func Decrypt(key, blob []byte) ([]byte, error) {
	if len(blob) < NonceSize {
		return nil, ErrAuth
	}
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}
	plaintext, err := aead.Open(nil, blob[:NonceSize], blob[NonceSize:], nil)
	if err != nil {
		return nil, ErrAuth
	}
	return plaintext, nil
}
