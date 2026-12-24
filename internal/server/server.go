// Package server builds Leviathan's HTTP handler tree: the JSON API
// routes and the embedded web UI.
package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/netip"
	"strings"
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
	Docker  string `json:"docker"`
}

// Deps are the pieces the HTTP layer is built from.
type Deps struct {
	DB         pinger
	Docker     pinger
	Auth       authenticator
	GraphQL    http.Handler // mounted at POST /graphql
	Playground http.Handler // optional; mounted at GET /graphql when set
	Mods       modUploader  // optional; mounted at POST /api/servers/{id}/mods when set

	// SecureCookies marks the session cookie HTTPS-only. Turn it off only
	// for local development over plain http://localhost.
	SecureCookies bool

	// TrustedProxies are the reverse proxies whose X-Forwarded-For header
	// is believed. For anyone else it's ignored.
	TrustedProxies []netip.Prefix
}

// New returns the app's root http.Handler.
func New(d Deps) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", handleHealth(d.DB, d.Docker))
	mux.Handle("POST /graphql", d.GraphQL)
	mux.Handle("GET /graphql", graphqlGET(d.GraphQL, d.Playground))
	mux.Handle("GET /", http.FileServerFS(web.Dist()))
	mux.HandleFunc("POST /api/login", handleLogin(d.Auth, d.SecureCookies, newLoginLimits()))
	mux.HandleFunc("POST /api/logout", handleLogout(d.Auth, d.SecureCookies))
	if d.Mods != nil {
		mux.HandleFunc("POST /api/servers/{id}/mods", handleModUpload(d.Mods))
	}

	return withSession(d.Auth, d.TrustedProxies, mux)
}

// graphqlGET sends WebSocket upgrades (subscriptions) to the GraphQL
// handler, and plain page loads to the playground when it's enabled.
func graphqlGET(gql, playground http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.EqualFold(r.Header.Get("Upgrade"), "websocket"):
			gql.ServeHTTP(w, r)
		case playground != nil:
			playground.ServeHTTP(w, r)
		default:
			http.NotFound(w, r)
		}
	}
}

// handleHealth reports app, database and Docker status. A database
// failure returns 503: nothing works without it. A Docker failure still
// returns 200 with status "degraded": login and the UI keep working, only
// game servers can't be managed.
func handleHealth(db, docker pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)

		defer cancel()

		resp := healthResponse{Status: "ok", Version: buildinfo.Version, DB: "ok", Docker: "ok"}

		status := http.StatusOK

		if err := docker.PingContext(ctx); err != nil {
			resp.Status = "degraded"
			resp.Docker = "error"
		}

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
