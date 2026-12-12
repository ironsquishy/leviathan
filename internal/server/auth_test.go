package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ironsquishy/leviathan/internal/service"
)

// fakeAuth accepts one username/password pair and one token.
type fakeAuth struct {
	authErr error // returned by Authenticate for any token but "good-token"
}

func (fakeAuth) Login(ctx context.Context, username, password string) (string, service.User, error) {
	if username == "alice" && password == "right-password" {
		return "good-token", service.User{ID: 1, Username: "alice"}, nil
	}
	return "", service.User{}, service.ErrInvalidCredentials
}

func (f fakeAuth) Authenticate(ctx context.Context, token string) (service.User, error) {
	if token == "good-token" {
		return service.User{ID: 1, Username: "alice"}, nil
	}
	if f.authErr != nil {
		return service.User{}, f.authErr
	}
	return service.User{}, service.ErrUnauthenticated
}

func (fakeAuth) Logout(ctx context.Context, token string) error { return nil }

func newTestServer(a authenticator, gql http.Handler) http.Handler {
	return New(Deps{DB: fakeDB{}, Auth: a, GraphQL: gql, SecureCookies: true})
}

func TestLogin(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		body        string
		wantCode    int
		wantCookie  bool
	}{
		{name: "correct password", contentType: "application/json", body: `{"username":"alice","password":"right-password"}`, wantCode: http.StatusOK, wantCookie: true},
		{name: "wrong password", contentType: "application/json", body: `{"username":"alice","password":"nope"}`, wantCode: http.StatusUnauthorized},
		{name: "form post is refused (CSRF)", contentType: "application/x-www-form-urlencoded", body: "username=alice&password=right-password", wantCode: http.StatusUnsupportedMediaType},
		{name: "bad JSON", contentType: "application/json", body: `{"username":`, wantCode: http.StatusBadRequest},
		{name: "oversized body", contentType: "application/json", body: `{"username":"` + strings.Repeat("a", 5000) + `"}`, wantCode: http.StatusBadRequest},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", tc.contentType)
			rec := httptest.NewRecorder()

			newTestServer(fakeAuth{}, http.NotFoundHandler()).ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("code = %d, want %d (body %s)", rec.Code, tc.wantCode, rec.Body)
			}

			var cookie *http.Cookie
			for _, c := range rec.Result().Cookies() {
				if c.Name == sessionCookie {
					cookie = c
				}
			}
			if !tc.wantCookie {
				if cookie != nil {
					t.Fatal("got a session cookie on a failed login")
				}
				return
			}
			if cookie == nil {
				t.Fatal("no session cookie set")
			}
			if cookie.Value != "good-token" || !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
				t.Fatalf("cookie = %+v, want HttpOnly, Secure, SameSite=Lax", cookie)
			}
		})
	}
}

func TestLogoutClearsCookie(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/logout", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: "good-token"})
	rec := httptest.NewRecorder()

	newTestServer(fakeAuth{}, http.NotFoundHandler()).ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("code = %d, want 204", rec.Code)
	}
	c := rec.Result().Cookies()
	if len(c) != 1 || c[0].MaxAge >= 0 {
		t.Fatalf("cookies = %+v, want one expired cookie", c)
	}
}

func TestSessionMiddleware(t *testing.T) {
	// whoami reports who the middleware put into the context.
	whoami := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, ok := service.UserFrom(r.Context()); ok {
			_, _ = w.Write([]byte(u.Username))
			return
		}
		_, _ = w.Write([]byte("anonymous"))
	})

	tests := []struct {
		name     string
		auth     fakeAuth
		cookie   string // "" = no cookie
		wantCode int
		wantBody string
	}{
		{name: "no cookie", wantCode: http.StatusOK, wantBody: "anonymous"},
		{name: "valid session", cookie: "good-token", wantCode: http.StatusOK, wantBody: "alice"},
		{name: "expired session", cookie: "old-token", wantCode: http.StatusOK, wantBody: "anonymous"},
		{name: "database error", auth: fakeAuth{authErr: errors.New("db down")}, cookie: "old-token", wantCode: http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/graphql", nil)
			if tc.cookie != "" {
				req.AddCookie(&http.Cookie{Name: sessionCookie, Value: tc.cookie})
			}
			rec := httptest.NewRecorder()

			newTestServer(tc.auth, whoami).ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("code = %d, want %d", rec.Code, tc.wantCode)
			}
			if tc.wantBody != "" && rec.Body.String() != tc.wantBody {
				t.Fatalf("body = %q, want %q", rec.Body.String(), tc.wantBody)
			}
		})
	}
}
