package acceso

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Magdalenagomezf/FlotaGuilhebe/backend/internal/respuesta"
)

const (
	cookieSesion = "sesion"
	// maxBody is plenty for a login request, in bytes.
	maxBody = 4 << 10
)

// Sesiones is what the HTTP layer needs from the service.
type Sesiones interface {
	Entrar(ctx context.Context, password string) (token string, err error)
	Vigente(ctx context.Context, token string) (bool, error)
	Cerrar(ctx context.Context, token string) error
}

// Handler exposes the sessions over HTTP.
type Handler struct {
	sesiones Sesiones
}

// NewHandler returns a Handler backed by sesiones.
func NewHandler(sesiones Sesiones) *Handler {
	return &Handler{sesiones: sesiones}
}

// Login opens a session when the password is right and sets its cookie.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&body); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "Pedido inválido")
		return
	}
	token, err := h.sesiones.Entrar(r.Context(), body.Password)
	if errors.Is(err, ErrPasswordIncorrecta) {
		respuesta.Error(w, http.StatusUnauthorized, "Contraseña incorrecta")
		return
	}
	if err != nil {
		errorInterno(w, r, err)
		return
	}
	http.SetCookie(w, nuevaCookie(token, int(duracionSesion.Seconds())))
	w.WriteHeader(http.StatusNoContent)
}

// Logout closes the current session. It must run behind RequerirSesion.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if err := h.sesiones.Cerrar(r.Context(), leerToken(r)); err != nil {
		errorInterno(w, r, err)
		return
	}
	http.SetCookie(w, nuevaCookie("", -1))
	w.WriteHeader(http.StatusNoContent)
}

// Sesion lets the app ask whether it is logged in. It must run behind
// RequerirSesion, which answers 401 when it is not.
func (h *Handler) Sesion(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

// RequerirSesion answers 401 to any request without an open session.
func (h *Handler) RequerirSesion(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		vigente := false
		if token := leerToken(r); token != "" {
			var err error
			if vigente, err = h.sesiones.Vigente(r.Context(), token); err != nil {
				errorInterno(w, r, err)
				return
			}
		}
		if !vigente {
			respuesta.Error(w, http.StatusUnauthorized, "Sesión no iniciada")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func leerToken(r *http.Request) string {
	c, err := r.Cookie(cookieSesion)
	if err != nil {
		return ""
	}
	return c.Value
}

func nuevaCookie(token string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     cookieSesion,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}

func errorInterno(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "acceso failed", "path", r.URL.Path, "err", err)
	respuesta.Error(w, http.StatusInternalServerError, "Error interno")
}
