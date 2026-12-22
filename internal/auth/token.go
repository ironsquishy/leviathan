package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math/big"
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

// passphraseAlphabet has no look-alike characters (no 0/o, 1/l/i), so a
// passphrase read out loud or over chat is typed right the first time.
const passphraseAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"

// NewPassphrase returns a random one-time passphrase like
// "k7mq-x2pd-9tva-hn4e": 16 characters from a 31-letter alphabet, about 79
// bits, far beyond guessing. Hyphens make it easy to read.
func NewPassphrase() (string, error) {
	const groups, perGroup = 4, 4

	b := make([]byte, 0, groups*perGroup+groups-1)
	for i := range groups * perGroup {
		if i > 0 && i%perGroup == 0 {
			b = append(b, '-')
		}

		// rand.Int picks evenly; byte % 31 would favour some letters.
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(passphraseAlphabet))))
		if err != nil {
			return "", fmt.Errorf("generate passphrase: %w", err)
		}
		b = append(b, passphraseAlphabet[n.Int64()])
	}

	return string(b), nil
}
