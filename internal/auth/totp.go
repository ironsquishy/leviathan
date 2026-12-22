package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"time"
)

// TOTP settings. Authenticator apps assume these values (RFC 6238 with
// SHA-1, 6 digits, 30 seconds), so changing them breaks many apps.
const (
	totpSecretBytes = 20 // 160 bits, what RFC 4226 recommends
	totpPeriod      = 30 // seconds each code lasts
	totpDigits      = 6
	totpModulo      = 1_000_000 // 10^totpDigits
	totpSkew        = 1         // also accept this many periods before and after
)

// totpIssuer is the name shown in the authenticator app.
const totpIssuer = "Leviathan"

// base32NoPad is how authenticator apps expect a secret to be written.
var base32NoPad = base32.StdEncoding.WithPadding(base32.NoPadding)

// NewTOTPSecret returns a random secret to share with an authenticator app.
func NewTOTPSecret() ([]byte, error) {
	b := make([]byte, totpSecretBytes)
	if _, err := rand.Read(b); err != nil {
		return nil, fmt.Errorf("generate totp secret: %w", err)
	}
	return b, nil
}

// EncodeTOTPSecret writes secret as text, for typing into an app by hand.
func EncodeTOTPSecret(secret []byte) string {
	return base32NoPad.EncodeToString(secret)
}

// TOTPURI returns the otpauth:// link that a QR code holds. Scanning it
// adds the account to an authenticator app.
func TOTPURI(username string, secret []byte) string {
	label := url.PathEscape(totpIssuer + ":" + username)
	q := url.Values{"secret": {EncodeTOTPSecret(secret)}, "issuer": {totpIssuer}}
	return "otpauth://totp/" + label + "?" + q.Encode()
}

// TOTPCode returns the 6-digit code for secret at time t.
func TOTPCode(secret []byte, t time.Time) string {
	return totpAt(secret, totpStep(t))
}

// VerifyTOTP checks code against secret at time now, allowing one period
// either side for clocks that are a little off. It returns the time step
// the code belongs to. Steps up to and including lastStep are refused, so
// a code that was already used can't be used again.
func VerifyTOTP(secret []byte, code string, now time.Time, lastStep int64) (step int64, ok bool) {
	current := totpStep(now)
	for s := current - totpSkew; s <= current+totpSkew; s++ {
		if s <= lastStep {
			continue
		}
		// Constant time, so how long it takes says nothing about the code.
		if subtle.ConstantTimeCompare([]byte(totpAt(secret, s)), []byte(code)) == 1 {
			return s, true
		}
	}
	return 0, false
}

// totpStep is how many 30-second periods have passed since 1970. The
// server and the app count the same steps, which is why no network is
// needed between them.
func totpStep(t time.Time) int64 {
	return t.Unix() / totpPeriod
}

// totpAt is the code for one step (RFC 4226, section 5.3).
func totpAt(secret []byte, step int64) string {
	// 1. Sign the step number with the secret.
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(step))
	mac := hmac.New(sha1.New, secret)
	mac.Write(msg[:])
	sum := mac.Sum(nil) // 20 bytes

	// 2. The last 4 bits pick where to read 4 bytes from.
	offset := sum[len(sum)-1] & 0x0f
	n := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff // drop the sign bit

	// 3. Keep the last 6 digits, with leading zeros.
	return fmt.Sprintf("%0*d", totpDigits, n%totpModulo)
}
