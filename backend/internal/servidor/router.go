// Package servidor wires the HTTP routes of the API.
package servidor

import (
	"io/fs"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/Magdalenagomezf/FlotaGuilhebe/backend/internal/acceso"
	"github.com/Magdalenagomezf/FlotaGuilhebe/backend/internal/respuesta"
)

// NewRouter returns the HTTP handler with every /api/v1 route mounted.
// Everything under /api needs a session, except salud and login. Any other path
// is served from web, the built frontend.
func NewRouter(web fs.FS, sesiones *acceso.Handler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.GetHead) // answer HEAD with the matching GET route

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/salud", salud)
		r.Post("/auth/login", sesiones.Login)

		// New endpoints go in this group, so they always require a session.
		r.Group(func(r chi.Router) {
			r.Use(sesiones.RequerirSesion)
			r.Get("/auth/sesion", sesiones.Sesion)
			r.Post("/auth/logout", sesiones.Logout)
		})
		// Not a "/*" route: that would also catch HEAD requests to GET endpoints.
		r.NotFound(sesiones.RequerirSesion(http.NotFoundHandler()).ServeHTTP)
		r.MethodNotAllowed(sesiones.RequerirSesion(http.HandlerFunc(metodoNoPermitido)).ServeHTTP)
	})
	// Unknown paths under /api get a plain 404 instead of the app.
	r.Group(func(r chi.Router) {
		r.Use(sesiones.RequerirSesion)
		r.Handle("/api", http.NotFoundHandler())
		r.Handle("/api/*", http.NotFoundHandler())
	})
	r.Get("/*", frontend(web))
	return r
}

func metodoNoPermitido(w http.ResponseWriter, _ *http.Request) {
	respuesta.Error(w, http.StatusMethodNotAllowed, "Método no permitido")
}

// salud lets the hosting check that the app is alive.
func salud(w http.ResponseWriter, _ *http.Request) {
	respuesta.JSON(w, http.StatusOK, map[string]string{"estado": "ok"})
}
