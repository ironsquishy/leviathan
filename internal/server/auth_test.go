package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ironsquishy/leviathan/internal/service"
)

// fakeAuth accepts one token and two accounts: alice, and tess who has 2FA
// on and whose code is always 123456.
type fakeAuth struct {
	authErr error // returned by Authenticate for any token but "good-token"
}

func (fakeAuth) Login(ctx context.Context, username, password, code string) (string, service.User, error) {
	if username == "tess" && password == "right-password" {
		switch code {
		case "":
			return "", service.User{}, service.ErrCodeRequired
		case "123456":
			return "good-token", service.User{ID: 2, Username: "tess"}, nil
		case "burst":
			return "", service.User{}, service.ErrTooManyTries
		}
		return "", service.User{}, service.ErrWrongCode
	}
	if username == "alice" && password == "right-password" {
		return "good-token", service.User{ID: 1, Username: "alice"}, nil
	}
	if username == "broken" {
		return "", service.User{}, errors.New("db down")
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
	return New(Deps{DB: fakeDB{}, Docker: fakeDB{}, Auth: a, GraphQL: gql, SecureCookies: true})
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
		{name: "database error", contentType: "application/json", body: `{"username":"broken","password":"right-password"}`, wantCode: http.StatusInternalServerError},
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

func TestLoginTwoFactor(t *testing.T) {
	h := newTestServer(fakeAuth{}, http.NotFoundHandler())
	login := func(password, code string) *httptest.ResponseRecorder {
		body := `{"username":"tess","password":"` + password + `","code":"` + code + `"}`
		req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	const askForCode = `"twoFactorRequired":true`

	// Leaving the code out isn't a failure, so it never locks the account.
	for range maxFailsPerUser + 1 {
		rec := login("right-password", "")
		if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), askForCode) {
			t.Fatalf("no code: %d %s", rec.Code, rec.Body)
		}
		if len(rec.Result().Cookies()) != 0 {
			t.Fatal("got a cookie before giving a code")
		}
	}

	// A wrong password must not reveal that the account has 2FA.
	if rec := login("nope", ""); strings.Contains(rec.Body.String(), "twoFactor") {
		t.Errorf("wrong password: %s", rec.Body)
	}

	if rec := login("right-password", "123456"); rec.Code != http.StatusOK || len(rec.Result().Cookies()) != 1 {
		t.Fatalf("right code: %d %s", rec.Code, rec.Body)
	}
	if rec := login("right-password", "burst"); rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") != "900" {
		t.Errorf("too many tries: %d, Retry-After %q", rec.Code, rec.Header().Get("Retry-After"))
	}

	// Wrong codes do count, and then the right one is refused too.
	for range maxFailsPerUser {
		if rec := login("right-password", "000000"); rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), askForCode) {
			t.Fatalf("wrong code: %d %s", rec.Code, rec.Body)
		}
	}
	if rec := login("right-password", "123456"); rec.Code != http.StatusTooManyRequests {
		t.Errorf("after too many wrong codes: %d, want 429", rec.Code)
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

func TestLoginRateLimit(t *testing.T) {
	// One server for the whole test, so its limiters remember failures.
	h := newTestServer(fakeAuth{}, http.NotFoundHandler())

	login := func(username, password, ip string) *httptest.ResponseRecorder {
		body := `{"username":"` + username + `","password":"` + password + `"}`
		req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = ip + ":1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	for i := range maxFailsPerUser {
		if rec := login("alice", "wrong", "10.0.0.1"); rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: code = %d, want 401", i+1, rec.Code)
		}
	}

	// Locked: even the right password is refused, and the username's
	// case doesn't get around it.
	rec := login("ALICE", "right-password", "10.0.0.1")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("locked login: code = %d, want 429", rec.Code)
	}
	if got := rec.Header().Get("Retry-After"); got != "900" {
		t.Fatalf("Retry-After = %q, want 900 (15 minutes)", got)
	}

	// Another username from the same IP is still under the IP limit.
	if rec := login("bob", "wrong", "10.0.0.1"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("other user: code = %d, want 401", rec.Code)
	}
}

func TestLoginIPLimit(t *testing.T) {
	h := newTestServer(fakeAuth{}, http.NotFoundHandler())

	login := func(username, ip string) int {
		body := `{"username":"` + username + `","password":"wrong"}`
		req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = ip + ":1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}

	// One failure each for many usernames, all from one IP.
	for i := range maxFailsPerIP {
		login(fmt.Sprintf("user%d", i), "10.0.0.2")
	}

	if code := login("new-user", "10.0.0.2"); code != http.StatusTooManyRequests {
		t.Fatalf("same IP: code = %d, want 429", code)
	}
	if code := login("new-user", "10.0.0.3"); code != http.StatusUnauthorized {
		t.Fatalf("other IP: code = %d, want 401", code)
	}
}

func TestClientIP(t *testing.T) {
	tests := []struct {
		remote string
		header string
		want   string
	}{
		{remote: "192.0.2.1:5000", want: "192.0.2.1"},
		{remote: "[2001:db8::1]:5000", want: "2001:db8::1"},
		{remote: "192.0.2.1:5000", header: "203.0.113.9", want: "192.0.2.1"}, // header ignored
	}

	for _, tc := range tests {
		t.Run(tc.remote, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/login", nil)
			req.RemoteAddr = tc.remote
			if tc.header != "" {
				req.Header.Set("X-Forwarded-For", tc.header)
			}
			if got := clientIP(req); got != tc.want {
				t.Fatalf("clientIP = %q, want %q", got, tc.want)
			}
		})
	}
}
