package acceso

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

// sesionesFake answers logins with entrar; no test here checks open sessions.
type sesionesFake struct {
	entrar     func(password string) (string, error)
	vigenteErr error
}

func (f sesionesFake) Entrar(_ context.Context, password string) (string, error) {
	return f.entrar(password)
}
func (f sesionesFake) Vigente(context.Context, string) (bool, error) { return false, f.vigenteErr }
func (f sesionesFake) Cerrar(context.Context, string) error          { return nil }

// soloClave accepts "clave", breaks with "rota" and rejects anything else.
func soloClave(password string) (string, error) {
	switch password {
	case "clave":
		return "token", nil
	case "rota":
		return "", errors.New("database down")
	}
	return "", ErrPasswordIncorrecta
}

func login(h *Handler, password, remoteAddr string, forwarded ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(`{"password":"`+password+`"}`))
	req.RemoteAddr = remoteAddr
	for _, f := range forwarded {
		req.Header.Add("X-Forwarded-For", f)
	}
	rec := httptest.NewRecorder()
	h.Login(rec, req)
	return rec
}

func wantStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status = %d, want %d (%s)", rec.Code, want, rec.Body)
	}
}

func TestLoginBlocksAfterTooManyFailures(t *testing.T) {
	h := NewHandler(sesionesFake{entrar: soloClave}, 0)
	ahora := time.Now()
	h.intentos.ahora = func() time.Time { return ahora }

	for range 10 {
		wantStatus(t, login(h, "otra", "10.0.0.1:1000"), http.StatusUnauthorized)
	}
	// Blocked even with the right password and from another port.
	rec := login(h, "clave", "10.0.0.1:2000")
	wantStatus(t, rec, http.StatusTooManyRequests)
	if got := rec.Header().Get("Retry-After"); got != strconv.Itoa(15*60) {
		t.Errorf("Retry-After = %q, want 900", got)
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Error("a blocked login must not set a cookie")
	}
	// Other connections are not affected.
	wantStatus(t, login(h, "clave", "10.0.0.2:1000"), http.StatusNoContent)

	ahora = ahora.Add(15*time.Minute - time.Second)
	wantStatus(t, login(h, "clave", "10.0.0.1:1000"), http.StatusTooManyRequests)
	ahora = ahora.Add(time.Second)
	wantStatus(t, login(h, "clave", "10.0.0.1:1000"), http.StatusNoContent)
}

func TestOnlyWrongPasswordsCount(t *testing.T) {
	h := NewHandler(sesionesFake{entrar: soloClave}, 0)
	const addr = "10.0.0.1:1000"

	for range 20 {
		wantStatus(t, login(h, "rota", addr), http.StatusInternalServerError)
	}
	for range 9 {
		wantStatus(t, login(h, "otra", addr), http.StatusUnauthorized)
	}
	// The right password starts the count again.
	wantStatus(t, login(h, "clave", addr), http.StatusNoContent)
	for range 10 {
		wantStatus(t, login(h, "otra", addr), http.StatusUnauthorized)
	}
	wantStatus(t, login(h, "otra", addr), http.StatusTooManyRequests)
}

func TestExpiredCountsAreForgotten(t *testing.T) {
	l := nuevoLimitador()
	ahora := time.Now()
	l.ahora = func() time.Time { return ahora }
	for i := range 100 {
		l.reservar(strconv.Itoa(i))
	}
	ahora = ahora.Add(ventanaFallos)
	l.reservar("nueva")
	if n := len(l.fallos); n != 1 {
		t.Errorf("%d counts kept, want only the new one", n)
	}
}

func TestConexion(t *testing.T) {
	tests := []struct {
		name       string
		proxies    int
		remoteAddr string
		forwarded  []string
		want       string
	}{
		{"direct", 0, "10.0.0.1:1000", nil, "10.0.0.1"},
		{"header ignored without proxies", 0, "10.0.0.1:1000", []string{"1.1.1.1"}, "10.0.0.1"},
		{"one proxy", 1, "10.0.0.1:1000", []string{"1.1.1.1"}, "1.1.1.1"},
		{"forged entries are on the left", 1, "10.0.0.1:1000", []string{"9.9.9.9, 1.1.1.1"}, "1.1.1.1"},
		{"forged separate header", 1, "10.0.0.1:1000", []string{"9.9.9.9", "1.1.1.1"}, "1.1.1.1"},
		{"two proxies", 2, "10.0.0.1:1000", []string{"9.9.9.9, 1.1.1.1, 2.2.2.2"}, "1.1.1.1"},
		{"missing header", 1, "10.0.0.1:1000", nil, "10.0.0.1"},
		{"invalid entry", 1, "10.0.0.1:1000", []string{"nada"}, "10.0.0.1"},
		{"IPv6 groups by /64", 0, "[2001:db8:1:2:aaaa::1]:1000", nil, "2001:db8:1:2::/64"},
		{"IPv4 inside IPv6", 0, "[::ffff:10.0.0.1]:1000", nil, "10.0.0.1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/", nil)
			req.RemoteAddr = tt.remoteAddr
			for _, f := range tt.forwarded {
				req.Header.Add("X-Forwarded-For", f)
			}
			if got := conexion(req, tt.proxies); got != tt.want {
				t.Errorf("conexion = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoginLimitsSimultaneousChecks(t *testing.T) {
	entraron := make(chan struct{})
	seguir := make(chan struct{})
	h := NewHandler(sesionesFake{entrar: func(string) (string, error) {
		entraron <- struct{}{}
		<-seguir
		return "token", nil
	}}, 0)
	h.esperaTurno = 20 * time.Millisecond

	codigos := make(chan int, maxSimultaneos)
	for i := range maxSimultaneos {
		go func() { codigos <- login(h, "clave", "10.0.1."+strconv.Itoa(i)+":1").Code }()
	}
	for range maxSimultaneos {
		<-entraron
	}
	wantStatus(t, login(h, "clave", "10.0.0.1:1"), http.StatusServiceUnavailable)

	close(seguir)
	for range maxSimultaneos {
		if code := <-codigos; code != http.StatusNoContent {
			t.Errorf("status = %d, want 204", code)
		}
	}
	// The turns are free again.
	go func() { <-entraron }()
	wantStatus(t, login(h, "clave", "10.0.0.1:1"), http.StatusNoContent)
}

func TestFailedSessionCheckReturns500(t *testing.T) {
	h := NewHandler(sesionesFake{vigenteErr: errors.New("database down")}, 0)
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("the request must not go through")
	})
	req := httptest.NewRequest("GET", "/api/v1/auth/sesion", nil)
	req.AddCookie(&http.Cookie{Name: cookieSesion, Value: "token"})
	rec := httptest.NewRecorder()
	h.RequerirSesion(next).ServeHTTP(rec, req)
	wantStatus(t, rec, http.StatusInternalServerError)
}
