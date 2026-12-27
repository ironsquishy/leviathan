// Package web embeds the built UI assets.
package web

import (
	"embed"
	"io/fs"
	"testing/fstest"
)

// all: includes files starting with a dot, so the committed
// dist/.gitkeep keeps this compiling before the UI is built.
//
//go:embed all:dist
var distFS embed.FS

// Shown when the binary was built without the UI (make ui wasn't run).
//
//go:embed placeholder.html
var placeholder []byte

// Dist returns the built UI with the "dist/" prefix stripped,
// so index.html is at the root. Without a build, it holds only a page
// that says how to make one.
func Dist() fs.FS {
	sub, err := fs.Sub(distFS, "dist")

	if err != nil {
		panic(err) // path is wrong for embed
	}

	if _, err := fs.Stat(sub, "index.html"); err != nil {
		// MapFS is a ready-made in-memory fs.FS from the standard library.
		return fstest.MapFS{"index.html": {Data: placeholder}}
	}

	return sub
}
