package server

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// handleSPA serves the built React app. Real files (index.html, assets)
// are served as they are. Any other path without a file extension, like
// /pods or /crew/42, gets index.html, so React Router can show the right
// screen when someone refreshes or opens a link directly.
func handleSPA(fsys fs.FS) http.Handler {
	files := http.FileServerFS(fsys)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")

		// A real file: let the file server handle it (and its caching).
		if name == "" || fileExists(fsys, name) {
			files.ServeHTTP(w, r)
			return
		}

		// A missing file (has an extension) or an unknown API path is a
		// real 404. Sending index.html there would hide bugs.
		if path.Ext(name) != "" || strings.HasPrefix(name, "api/") {
			http.NotFound(w, r)
			return
		}

		// An app route: serve index.html and let React Router take over.
		// no-cache makes browsers check for a new build each visit.
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, fsys, "index.html")
	})
}

// fileExists reports whether name is a regular file in fsys.
func fileExists(fsys fs.FS, name string) bool {
	info, err := fs.Stat(fsys, name)
	return err == nil && !info.IsDir()
}
