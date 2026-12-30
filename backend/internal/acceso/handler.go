package acceso

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/Magdalenagomezf/FlotaGuilhebe/backend/internal/respuesta"
)

const (
	cookieSesion = "sesion"
	// maxBody is plenty for a login request, in bytes.
	maxBody = 4 << 10
	// maxSimultaneos is how many passwords are checked at once. bcrypt is slow
	// on purpose, so without a limit many logins could take all the CPU.
	maxSimultaneos = 4
)

// Sesiones is what the HTTP layer needs from the service.
type Sesiones interface {
	Entrar(ctx context.Context, password string) (token string, err error)
	Vigente(ctx context.Context, token string) (bool, error)
	Cerrar(ctx context.Context, token string) error
}

// Handler exposes the sessions over HTTP.
type Handler struct {
	sesiones    Sesiones
	proxies     int
	intentos    *limitador
	turnos      chan struct{} // one slot per password being checked
	esperaTurno time.Duration
}

// NewHandler returns a Handler backed by sesiones. proxies is how many trusted
// proxies sit in front of the app.
func NewHandler(sesiones Sesiones, proxies int) *Handler {
	return &Handler{
		sesiones:    sesiones,
		proxies:     proxies,
		intentos:    nuevoLimitador(),
		turnos:      make(chan struct{}, maxSimultaneos),
		esperaTurno: 5 * time.Second,
	}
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

	origen := conexion(r, h.proxies)
	if espera, ok := h.intentos.reservar(origen); !ok {
		slog.WarnContext(r.Context(), "login blocked: too many wrong passwords", "origen", origen)
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(espera.Seconds()))))
		respuesta.Error(w, http.StatusTooManyRequests, "Demasiados intentos. Probá de nuevo en unos minutos.")
		return
	}
	if !h.tomarTurno(r.Context()) {
		h.intentos.devolver(origen)
		respuesta.Error(w, http.StatusServiceUnavailable, "Servidor ocupado")
		return
	}
	defer h.dejarTurno()

	token, err := h.sesiones.Entrar(r.Context(), body.Password)
	if errors.Is(err, ErrPasswordIncorrecta) {
		respuesta.Error(w, http.StatusUnauthorized, "Contraseña incorrecta")
		return
	}
	if err != nil {
		h.intentos.devolver(origen)
		errorInterno(w, r, err)
		return
	}
	h.intentos.olvidar(origen)
	http.SetCookie(w, nuevaCookie(token, int(duracionSesion.Seconds())))
	w.WriteHeader(http.StatusNoContent)
}

// tomarTurno waits for a slot to check a password and reports whether it got one.
func (h *Handler) tomarTurno(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, h.esperaTurno)
	defer cancel()
	select {
	case h.turnos <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	}
}

func (h *Handler) dejarTurno() { <-h.turnos }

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
