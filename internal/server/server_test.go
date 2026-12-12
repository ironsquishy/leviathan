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

// fakeDB satisfies the pinger interface without a real database.
type fakeDB struct{ err error }

func (f fakeDB) PingContext(ctx context.Context) error { return f.err }

var okHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	_, _ = w.Write([]byte("graphql"))
})

func TestHealth(t *testing.T) {
	tests := []struct {
		name       string
		pingErr    error
		wantCode   int
		wantStatus string
		wantDB     string
	}{
		{name: "db up", pingErr: nil, wantCode: http.StatusOK, wantStatus: "ok", wantDB: "ok"},
		{name: "db down", pingErr: errors.New("disk on fire"), wantCode: http.StatusServiceUnavailable, wantStatus: "degraded", wantDB: "error"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
			rec := httptest.NewRecorder()

			New(Deps{DB: fakeDB{err: tc.pingErr}, Auth: fakeAuth{}, GraphQL: http.NotFoundHandler()}).ServeHTTP(rec, req)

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
			if body.Status != tc.wantStatus || body.DB != tc.wantDB {
				t.Fatalf("body = %+v, want status=%q db=%q", body, tc.wantStatus, tc.wantDB)
			}
		})
	}
}

func TestRouting(t *testing.T) {
	tests := []struct {
		name     string
		method   string
		path     string
		wantCode int
		wantBody string // substring; "" means don't check
	}{
		{name: "index page", method: http.MethodGet, path: "/", wantCode: http.StatusOK, wantBody: "Leviathan"},
		{name: "health rejects POST", method: http.MethodPost, path: "/api/health", wantCode: http.StatusMethodNotAllowed},
		{name: "missing file", method: http.MethodGet, path: "/nope.js", wantCode: http.StatusNotFound},
		{name: "graphql POST is routed", method: http.MethodPost, path: "/graphql", wantCode: http.StatusOK, wantBody: "graphql"},
		{name: "playground off by default", method: http.MethodGet, path: "/graphql", wantCode: http.StatusNotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()

			// New(fakeDB{}).ServeHTTP(rec, req)
			New(Deps{DB: fakeDB{}, Auth: fakeAuth{}, GraphQL: okHandler}).ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("code = %d, want %d", rec.Code, tc.wantCode)
			}
			if tc.wantBody != "" && !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Fatalf("body missing %q: %s", tc.wantBody, rec.Body.String())
			}
		})
	}
}
