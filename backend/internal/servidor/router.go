// Package servidor wires the HTTP routes of the API.
package servidor

import (
	"encoding/json"
	"io/fs"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// NewRouter returns the HTTP handler with every /api/v1 route mounted.
// Any other path is served from web, the built frontend.
func NewRouter(web fs.FS) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.GetHead) // answer HEAD with the matching GET route

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/salud", salud)
	})
	// Unknown paths under /api get a plain 404 instead of the app.
	r.Handle("/api", http.NotFoundHandler())
	r.Handle("/api/*", http.NotFoundHandler())
	r.Get("/*", frontend(web))
	return r
}

// salud lets the hosting check that the app is alive.
func salud(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"estado": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
