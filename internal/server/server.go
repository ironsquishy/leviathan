// Package server builds Leviathan's HTTP handler tree: the JSON API
// routes and the embedded web UI.
package server

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/ironsquishy/leviathan/internal/buildinfo"
	"github.com/ironsquishy/leviathan/web"
)

// pinger is the only thing the health check needs from the database.
// Declaring it here, where it's used, keeps this package independent of
// the store package and makes it trivial to fake in tests.
type pinger interface {
	PingContext(ctx context.Context) error
}

type healthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
	DB      string `json:"db"`
}

// Deps are the pieces the HTTP layer is built from.
type Deps struct {
	DB         pinger
	Auth       authenticator
	GraphQL    http.Handler // mounted at POST /graphql
	Playground http.Handler // optional; mounted at GET /graphql when set

	// SecureCookies marks the session cookie HTTPS-only. Turn it off only
	// for local development over plain http://localhost.
	SecureCookies bool
}

// New returns the app's root http.Handler.
func New(d Deps) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", handleHealth(d.DB))
	mux.Handle("POST /graphql", d.GraphQL)
	if d.Playground != nil {
		mux.Handle("GET /graphql", d.Playground)
	}
	mux.Handle("GET /", http.FileServerFS(web.Dist()))
	mux.HandleFunc("POST /api/login", handleLogin(d.Auth, d.SecureCookies, newLoginLimits()))
	mux.HandleFunc("POST /api/logout", handleLogout(d.Auth, d.SecureCookies))

	return withSession(d.Auth, mux)
}

// handleHealth reports app and database status; it returns 503 if the database is unreachable.
func handleHealth(db pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)

		defer cancel()

		resp := healthResponse{Status: "ok", Version: buildinfo.Version, DB: "ok"}

		status := http.StatusOK

		if err := db.PingContext(ctx); err != nil {
			resp.Status = "degraded"
			resp.DB = "error"
			status = http.StatusServiceUnavailable
		}

		writeJSON(w, status, resp)
	}
}

// writeJSON sends v as a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // headers are sent; nothing useful to do on error yet
}
