package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// boxKeyBytes is the key size: 32 bytes selects AES-256.
const boxKeyBytes = 32

// ErrCannotDecrypt means sealed data was changed, or was sealed with a
// different key or label.
var ErrCannotDecrypt = errors.New("can't decrypt: wrong key or damaged data")

// Box encrypts small secrets before they go in the database. Passwords
// are hashed instead, but a TOTP secret has to be read back to check
// codes, so it can only be encrypted.
type Box struct {
	aead cipher.AEAD
}

// NewBox returns a Box that uses key, which must be 32 bytes.
func NewBox(key []byte) (*Box, error) {
	if len(key) != boxKeyBytes {
		return nil, fmt.Errorf("key is %d bytes, want %d", len(key), boxKeyBytes)
	}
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

// OpenBox returns a Box using the key file at path, creating the file with
// a new random key the first time.
func OpenBox(path string) (*Box, error) {
	key, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		key, err = createKey(path)
	}
	if err != nil {
		return nil, fmt.Errorf("secret key: %w", err)
	}

	box, err := NewBox(key)
	if err != nil {
		return nil, fmt.Errorf("secret key %s: %w", path, err)
	}
	return box, nil
}

// createKey writes a new random key to path, readable only by its owner.
// O_EXCL makes it fail rather than overwrite a key that already exists.
func createKey(path string) ([]byte, error) {
	key := make([]byte, boxKeyBytes)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, err
	}
	_, err = f.Write(key)
	if err := errors.Join(err, f.Close()); err != nil {
		os.Remove(path) // don't leave half a key behind
		return nil, err
	}
	return key, nil
}

// Seal encrypts plain. label says what it belongs to, such as "totp:7",
// and must be the same in Open. It isn't secret, but it stops someone who
// can edit the database from copying one user's secret onto another.
func (b *Box) Seal(plain []byte, label string) ([]byte, error) {
	nonce := make([]byte, b.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	// Seal appends to its first argument, so the result is nonce + data.
	return b.aead.Seal(nonce, nonce, plain, []byte(label)), nil
}

// Open decrypts what Seal returned, or returns ErrCannotDecrypt.
func (b *Box) Open(sealed []byte, label string) ([]byte, error) {
	n := b.aead.NonceSize()
	if len(sealed) < n {
		return nil, ErrCannotDecrypt
	}
	plain, err := b.aead.Open(nil, sealed[:n], sealed[n:], []byte(label))
	if err != nil {
		return nil, ErrCannotDecrypt
	}
	return plain, nil
}
