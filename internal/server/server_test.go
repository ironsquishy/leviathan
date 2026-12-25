package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeDB satisfies the pinger interface without a real database. It
// stands in for Docker too, since both only need PingContext.
type fakeDB struct{ err error }

func (f fakeDB) PingContext(ctx context.Context) error { return f.err }

var okHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	_, _ = w.Write([]byte("graphql"))
})

func TestHealth(t *testing.T) {
	tests := []struct {
		name       string
		dbErr      error
		dockerErr  error
		wantCode   int
		wantStatus string
		wantDB     string
		wantDocker string
	}{
		{name: "all up", wantCode: http.StatusOK, wantStatus: "ok", wantDB: "ok", wantDocker: "ok"},
		{name: "docker down", dockerErr: errors.New("no socket"), wantCode: http.StatusOK, wantStatus: "degraded", wantDB: "ok", wantDocker: "error"},
		{name: "db down", dbErr: errors.New("disk on fire"), wantCode: http.StatusServiceUnavailable, wantStatus: "degraded", wantDB: "error", wantDocker: "ok"},
		{name: "both down", dbErr: errors.New("disk on fire"), dockerErr: errors.New("no socket"), wantCode: http.StatusServiceUnavailable, wantStatus: "degraded", wantDB: "error", wantDocker: "error"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
			rec := httptest.NewRecorder()

			New(Deps{DB: fakeDB{err: tc.dbErr}, Docker: fakeDB{err: tc.dockerErr}, Auth: fakeAuth{}, GraphQL: http.NotFoundHandler()}).ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("code = %d, want %d", rec.Code, tc.wantCode)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Fatalf("Content-Type = %q, want application/json", ct)
			}

			var body healthResponse
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body.Status != tc.wantStatus || body.DB != tc.wantDB || body.Docker != tc.wantDocker {
				t.Fatalf("body = %+v, want status=%q db=%q docker=%q", body, tc.wantStatus, tc.wantDB, tc.wantDocker)
			}
		})
	}
}

func TestRouting(t *testing.T) {
	tests := []struct {
		name     string
		method   string
		path     string
		upgrade  bool // send "Upgrade: websocket" like a subscription
		wantCode int
		wantBody string // substring; "" means don't check
	}{
		{name: "index page", method: http.MethodGet, path: "/", wantCode: http.StatusOK, wantBody: "Leviathan"},
		{name: "health rejects POST", method: http.MethodPost, path: "/api/health", wantCode: http.StatusMethodNotAllowed},
		{name: "missing file", method: http.MethodGet, path: "/nope.js", wantCode: http.StatusNotFound},
		{name: "app route gets index page", method: http.MethodGet, path: "/pods", wantCode: http.StatusOK, wantBody: "Leviathan"},
		{name: "nested app route gets index page", method: http.MethodGet, path: "/crew/42", wantCode: http.StatusOK, wantBody: "Leviathan"},
		{name: "unknown api path", method: http.MethodGet, path: "/api/nope", wantCode: http.StatusNotFound},
		{name: "graphql POST is routed", method: http.MethodPost, path: "/graphql", wantCode: http.StatusOK, wantBody: "graphql"},
		{name: "playground off by default", method: http.MethodGet, path: "/graphql", wantCode: http.StatusNotFound},
		{name: "graphql websocket is routed", method: http.MethodGet, path: "/graphql", upgrade: true, wantCode: http.StatusOK, wantBody: "graphql"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			if tc.upgrade {
				req.Header.Set("Upgrade", "websocket")
			}
			rec := httptest.NewRecorder()

			// New(fakeDB{}).ServeHTTP(rec, req)
			New(Deps{DB: fakeDB{}, Docker: fakeDB{}, Auth: fakeAuth{}, GraphQL: okHandler}).ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("code = %d, want %d", rec.Code, tc.wantCode)
			}
			if tc.wantBody != "" && !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Fatalf("body missing %q: %s", tc.wantBody, rec.Body.String())
			}
		})
	}
}
