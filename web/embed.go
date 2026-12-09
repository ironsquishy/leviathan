// Package web embeds the built UI assets.
package web

import (
	"embed"
	"io/fs"
)

//go:embed dist
var distFS embed.FS

// Dist returns the built UI with the "dist/" prefix stripped,
// so index.html is at the root.
func Dist() fs.FS {
	sub, err := fs.Sub(distFS, "dist")

	if err != nil {
		panic(err) // path is wrong for embed
	}

	return sub
}
