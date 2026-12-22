package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"mime"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ironsquishy/leviathan/internal/ratelimit"
	"github.com/ironsquishy/leviathan/internal/service"
)

// sessionCookie is the name of the cookie that holds the session token.
const sessionCookie = "leviathan_session"

// maxLoginBody caps the login request size; a username, password and code
// are tiny.
const maxLoginBody = 4 << 10 // 4 KiB

// Failed-login limits. The username limit protects one account from
// guessing; the IP limit stops one machine from trying many usernames.
const (
	maxFailsPerUser = 5
	maxFailsPerIP   = 20
	failWindow      = 15 * time.Minute
)

// loginLimits holds the two failed-login limiters.
type loginLimits struct {
	byUser *ratelimit.Limiter
	byIP   *ratelimit.Limiter
}

// authenticator is what the HTTP layer needs from the auth service.
type authenticator interface {
	Login(ctx context.Context, username, password, code string) (string, service.User, error)
	Authenticate(ctx context.Context, token string) (service.User, error)
	Logout(ctx context.Context, token string) error
}

func newLoginLimits() loginLimits {
	return loginLimits{
		byUser: ratelimit.New(maxFailsPerUser, failWindow),
		byIP:   ratelimit.New(maxFailsPerIP, failWindow),
	}
}

// clientIP returns the IP address of the machine that connected. It
// ignores X-Forwarded-For, which any client can fake.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// withSession is middleware: it runs before every handler. It puts the
// client's IP into the request's context for the audit log and, if the
// request carries a valid session cookie, the user too. It never rejects
// a request itself; handlers and the service layer decide what needs a
// login.
func withSession(a authenticator, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r = r.WithContext(service.WithClientIP(r.Context(), clientIP(r)))

		c, err := r.Cookie(sessionCookie)
		if err != nil || c.Value == "" {
			next.ServeHTTP(w, r)
			return
		}

		u, err := a.Authenticate(r.Context(), c.Value)

		switch {
		case err == nil:
			r = r.WithContext(service.WithUser(r.Context(), u))
		case errors.Is(err, service.ErrUnauthenticated):
			// Expired or unknown token carry on as a logged out visitor
		default:
			slog.ErrorContext(r.Context(), "check session", "err", err)
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Code     string `json:"code"` // only for accounts with 2FA on
}

type loginResponse struct {
	Username string `json:"username"`
}

type errorResponse struct {
	Error string `json:"error"`

	// TwoFactorRequired tells the login screen that the password was right
	// and to ask for a code. It's left out of every other error.
	TwoFactorRequired bool `json:"twoFactorRequired,omitempty"`
}

// handleLogin checks credentials and sets the session cookie. Accounts with
// 2FA on take two requests: the first, without a code, is answered with
// twoFactorRequired, and the second repeats the password with the code.
func handleLogin(a authenticator, secure bool, limits loginLimits) http.HandlerFunc {
	// Requiring JSON blocks cross-site HTML form posts (CSRF): a browser
	// won't send application/json to another site without a CORS check.
	return func(w http.ResponseWriter, r *http.Request) {

		if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
			writeJSON(w, http.StatusUnsupportedMediaType, errorResponse{Error: "expected application/json"})
			return
		}

		var req loginRequest
		r.Body = http.MaxBytesReader(w, r.Body, maxLoginBody)
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON body"})
			return
		}

		ip := clientIP(r)
		user := strings.ToLower(req.Username)

		// Check both limits before touching the password, so a locked
		// account can't be guessed even with the right password.
		okIP, waitIP := limits.byIP.Allow(ip)
		okUser, waitUser := limits.byUser.Allow(user)
		if !okIP || !okUser {
			wait := max(waitIP, waitUser)
			w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
			writeJSON(w, http.StatusTooManyRequests, errorResponse{Error: "too many login attempts, try again later"})
			return
		}

		token, u, err := a.Login(r.Context(), req.Username, req.Password, req.Code)
		if errors.Is(err, service.ErrInvalidCredentials) {
			limits.byIP.Fail(ip)
			limits.byUser.Fail(user)
			writeJSON(w, http.StatusUnauthorized, errorResponse{Error: err.Error()})
			return
		}
		if errors.Is(err, service.ErrCodeRequired) {
			// Not a failure, so it doesn't count towards the limits. It
			// doesn't reset them either: that takes a finished login.
			writeJSON(w, http.StatusUnauthorized, errorResponse{Error: err.Error(), TwoFactorRequired: true})
			return
		}
		if errors.Is(err, service.ErrWrongCode) {
			limits.byIP.Fail(ip)
			limits.byUser.Fail(user)
			writeJSON(w, http.StatusUnauthorized, errorResponse{Error: err.Error(), TwoFactorRequired: true})
			return
		}
		if errors.Is(err, service.ErrTooManyTries) {
			w.Header().Set("Retry-After", strconv.Itoa(int(failWindow.Seconds())))
			writeJSON(w, http.StatusTooManyRequests, errorResponse{Error: err.Error()})
			return
		}
		if err != nil {
			slog.ErrorContext(r.Context(), "login", "err", err)
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
			return
		}

		limits.byUser.Reset(user)

		http.SetCookie(w, &http.Cookie{
			Name:     sessionCookie,
			Value:    token,
			Path:     "/",
			MaxAge:   int(service.SessionTTL.Seconds()),
			HttpOnly: true,                 // JavaScript can't read it, so XSS can't steal it
			Secure:   secure,               // only sent over HTTPS
			SameSite: http.SameSiteLaxMode, // not sent on cross-site POSTs
		})
		writeJSON(w, http.StatusOK, loginResponse{Username: u.Username})
	}
}

// handleLogout ends the session and clears the cookie.
func handleLogout(a authenticator, secure bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(sessionCookie); err == nil && c.Value != "" {
			if err := a.Logout(r.Context(), c.Value); err != nil {
				slog.ErrorContext(r.Context(), "logout", "err", err)
				writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
				return
			}
		}

		http.SetCookie(w, &http.Cookie{
			Name:     sessionCookie,
			Value:    "",
			Path:     "/",
			MaxAge:   -1, // tells the browser to delete it now
			HttpOnly: true,
			Secure:   secure,
			SameSite: http.SameSiteLaxMode,
		})

		w.WriteHeader(http.StatusNoContent)
	}
}
