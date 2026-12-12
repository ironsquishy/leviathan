package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// tokenBytes is how much randomness goes into a session token.
// 32 bytes (256 bits) can't be guessed.
const tokenBytes = 32

// NewToken returns a random, URL-safe session token. Give it to the
// browser in a cookie; store only HashToken(token) in the database.
func NewToken() (string, error) {
	b := make([]byte, tokenBytes)

	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(b), nil
}

// HashToken returns the SHA-256 of token as hex. Storing the hash means
// a leaked database can't be used to hijack sessions.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
