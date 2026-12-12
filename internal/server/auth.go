package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"mime"
	"net/http"

	"github.com/ironsquishy/leviathan/internal/service"
)

// sessionCookie is the name of the cookie that holds the session token.
const sessionCookie = "leviathan_session"

// maxLoginBody caps the login request size; a username and password are tiny.
const maxLoginBody = 4 << 10 // 4 KiB

// authenticator is what the HTTP layer needs from the auth service.
type authenticator interface {
	Login(ctx context.Context, username, password string) (string, service.User, error)
	Authenticate(ctx context.Context, token string) (service.User, error)
	Logout(ctx context.Context, token string) error
}

// withSession is middleware: it runs before every handler. If the request
// carries a valid session cookie, it puts the user into the request's
// context. It never rejects a request itself; handlers and the service
// layer decide what needs a login.
func withSession(a authenticator, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
}

type loginResponse struct {
	Username string `json:"username"`
}

type errorResponse struct {
	Error string `json:"error"`
}

// handleLogin checks credentials and sets the session cookie.
func handleLogin(a authenticator, secure bool) http.HandlerFunc {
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

		token, u, err := a.Login(r.Context(), req.Username, req.Password)
		if errors.Is(err, service.ErrInvalidCredentials) {
			writeJSON(w, http.StatusUnauthorized, errorResponse{Error: err.Error()})
			return
		}
		if err != nil {
			slog.ErrorContext(r.Context(), "login", "err", err)
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
			return
		}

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
