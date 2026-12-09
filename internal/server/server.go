// Package server builds Leviathan's HTTP handler tree: the JSON API
// routes and the embedded web UI.
package server

import (
	"encoding/json"
	"net/http"

	"github.com/ironsquishy/leviathan/internal/buildinfo"
	"github.com/ironsquishy/leviathan/web"
)

type healthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// writeJSON sends v as a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // headers are sent; nothing useful to do on error yet
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{
		Status:  "ok",
		Version: buildinfo.Version,
	})
}

// New returns the app's root http.Handler
func New() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", handleHealth)
	mux.Handle("GET /", http.FileServerFS(web.Dist()))

	return mux
}
