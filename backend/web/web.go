// Package web embeds the built frontend so the API binary serves it (ADR-05).
//
// The Docker build (and `make build`) copies frontend/dist into web/dist.
// In local development dist only holds .gitkeep and the app runs on Vite.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// Files returns the built frontend, rooted at dist/.
func Files() fs.FS {
	files, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // dist is always embedded, so this cannot fail
	}
	return files
}
