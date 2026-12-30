package acceso_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Magdalenagomezf/FlotaGuilhebe/backend/internal/acceso"
	"github.com/Magdalenagomezf/FlotaGuilhebe/backend/internal/database"
	"github.com/Magdalenagomezf/FlotaGuilhebe/backend/internal/servidor"
	"github.com/Magdalenagomezf/FlotaGuilhebe/backend/internal/testdb"
)

const password = "camiones-2026"

func setup(t *testing.T) (*acceso.Servicio, *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	dsn := testdb.New(t)
	if err := database.Migrate(ctx, dsn); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	pool, err := database.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(pool.Close)
	return acceso.NewServicio(pool), pool
}

func configurar(t *testing.T, s *acceso.Servicio, clave string) {
	t.Helper()
	if err := s.ConfigurarPassword(context.Background(), clave); err != nil {
		t.Fatalf("ConfigurarPassword: %v", err)
	}
}

func request(h http.Handler, method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func countSesiones(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM sesion").Scan(&n); err != nil {
		t.Fatalf("count sesion: %v", err)
	}
	return n
}

func TestLoginAndLogout(t *testing.T) {
	s, pool := setup(t)
	configurar(t, s, password)
	h := servidor.NewRouter(fstest.MapFS{}, acceso.NewHandler(s, 0))

	rec := request(h, "POST", "/api/v1/auth/login", `{"password":"`+password+`"}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("login status = %d, want 204 (%s)", rec.Code, rec.Body)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	c := cookies[0]
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/" {
		t.Errorf("cookie flags = %+v, want HttpOnly, Secure, SameSite=Lax, Path=/", c)
	}
	if want := 180 * 24 * 60 * 60; c.MaxAge != want {
		t.Errorf("MaxAge = %d, want %d", c.MaxAge, want)
	}

	var hash string
	var expira time.Time
	if err := pool.QueryRow(context.Background(), "SELECT token_hash, expira_en FROM sesion").Scan(&hash, &expira); err != nil {
		t.Fatalf("read sesion: %v", err)
	}
	if strings.Contains(hash, c.Value) {
		t.Error("the raw token must not be stored")
	}
	if d := time.Until(expira) - 180*24*time.Hour; d.Abs() > time.Minute {
		t.Errorf("expira_en = %v, want 180 days from now", expira)
	}

	if rec := request(h, "GET", "/api/v1/auth/sesion", "", c); rec.Code != http.StatusNoContent {
		t.Fatalf("sesion status = %d, want 204", rec.Code)
	}

	rec = request(h, "POST", "/api/v1/auth/logout", "", c)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d, want 204", rec.Code)
	}
	if out := rec.Result().Cookies(); len(out) != 1 || out[0].MaxAge >= 0 {
		t.Errorf("logout must delete the cookie, got %+v", out)
	}
	// The old cookie is useless even if somebody kept a copy.
	if rec := request(h, "GET", "/api/v1/auth/sesion", "", c); rec.Code != http.StatusUnauthorized {
		t.Fatalf("status after logout = %d, want 401", rec.Code)
	}
}

func TestLoginRejects(t *testing.T) {
	s, pool := setup(t)
	configurar(t, s, password)
	h := servidor.NewRouter(fstest.MapFS{}, acceso.NewHandler(s, 0))

	tests := []struct {
		name, body string
		want       int
	}{
		{"wrong password", `{"password":"otra"}`, http.StatusUnauthorized},
		{"empty password", `{"password":""}`, http.StatusUnauthorized},
		{"longer than bcrypt reads", `{"password":"` + strings.Repeat("a", 100) + `"}`, http.StatusUnauthorized},
		{"not JSON", `password`, http.StatusBadRequest},
		{"huge body", `{"password":"` + strings.Repeat("a", 10_000) + `"}`, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := request(h, "POST", "/api/v1/auth/login", tt.body)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}
			if len(rec.Result().Cookies()) != 0 {
				t.Error("a rejected login must not set a cookie")
			}
		})
	}
	if n := countSesiones(t, pool); n != 0 {
		t.Errorf("%d sessions stored, want 0", n)
	}
}

func TestExpiredOrUnknownSessionIsRejected(t *testing.T) {
	s, pool := setup(t)
	configurar(t, s, password)
	h := servidor.NewRouter(fstest.MapFS{}, acceso.NewHandler(s, 0))
	token, err := s.Entrar(context.Background(), password)
	if err != nil {
		t.Fatalf("Entrar: %v", err)
	}

	unknown := &http.Cookie{Name: "sesion", Value: "inventado"}
	if rec := request(h, "GET", "/api/v1/auth/sesion", "", unknown); rec.Code != http.StatusUnauthorized {
		t.Errorf("unknown token status = %d, want 401", rec.Code)
	}

	if _, err := pool.Exec(context.Background(), "UPDATE sesion SET expira_en = now() - interval '1 second'"); err != nil {
		t.Fatalf("expire: %v", err)
	}
	expired := &http.Cookie{Name: "sesion", Value: token}
	if rec := request(h, "GET", "/api/v1/auth/sesion", "", expired); rec.Code != http.StatusUnauthorized {
		t.Errorf("expired token status = %d, want 401", rec.Code)
	}

	// The next login cleans up expired sessions.
	if _, err := s.Entrar(context.Background(), password); err != nil {
		t.Fatalf("Entrar: %v", err)
	}
	if n := countSesiones(t, pool); n != 1 {
		t.Errorf("%d sessions stored, want only the new one", n)
	}
}

func TestConfigurarPassword(t *testing.T) {
	s, pool := setup(t)
	ctx := context.Background()

	if err := s.ConfigurarPassword(ctx, ""); !errors.Is(err, acceso.ErrSinPassword) {
		t.Fatalf("first start without password: err = %v, want ErrSinPassword", err)
	}
	if err := s.ConfigurarPassword(ctx, strings.Repeat("a", 73)); err == nil {
		t.Fatal("a password bcrypt cannot hash must be an error")
	}

	configurar(t, s, password)
	var hash string
	if err := pool.QueryRow(ctx, "SELECT password_hash FROM configuracion").Scan(&hash); err != nil {
		t.Fatalf("read hash: %v", err)
	}
	if !strings.HasPrefix(hash, "$2") {
		t.Errorf("password_hash = %q, want a bcrypt hash", hash)
	}
	token, err := s.Entrar(ctx, password)
	if err != nil {
		t.Fatalf("Entrar: %v", err)
	}

	// Restarting with the same password, or without one, keeps sessions open.
	configurar(t, s, password)
	configurar(t, s, "")
	if ok, err := s.Vigente(ctx, token); err != nil || !ok {
		t.Fatalf("Vigente after restart = %v, %v, want true", ok, err)
	}

	// A new password replaces the old one and closes every session.
	configurar(t, s, "otra-clave")
	if ok, err := s.Vigente(ctx, token); err != nil || ok {
		t.Errorf("Vigente after password change = %v, %v, want false", ok, err)
	}
	if _, err := s.Entrar(ctx, password); !errors.Is(err, acceso.ErrPasswordIncorrecta) {
		t.Errorf("old password: err = %v, want ErrPasswordIncorrecta", err)
	}
	if _, err := s.Entrar(ctx, "otra-clave"); err != nil {
		t.Errorf("new password: %v", err)
	}
}

func TestLoginDuringPasswordChangeIsRejected(t *testing.T) {
	s, pool := setup(t)
	configurar(t, s, password)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// A password change that has not committed yet: logins still read the old hash.
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if _, err := tx.Exec(ctx, "UPDATE configuracion SET password_hash = 'new'"); err != nil {
		t.Fatalf("change password: %v", err)
	}

	result := make(chan error, 1)
	go func() {
		_, err := s.Entrar(ctx, password)
		result <- err
	}()

	// Commit only once the login is waiting for the change to finish.
	for waiting := false; !waiting; {
		select {
		case err := <-result:
			t.Fatalf("login did not wait for the password change (err = %v)", err)
		case <-time.After(20 * time.Millisecond):
		}
		err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock')`).Scan(&waiting)
		if err != nil {
			t.Fatalf("check locks: %v", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}
	if err := <-result; !errors.Is(err, acceso.ErrPasswordIncorrecta) {
		t.Errorf("err = %v, want ErrPasswordIncorrecta", err)
	}
	if n := countSesiones(t, pool); n != 0 {
		t.Errorf("%d sessions stored, want 0", n)
	}
}
