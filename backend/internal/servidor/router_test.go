package servidor_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Magdalenagomezf/FlotaGuilhebe/backend/internal/servidor"
)

func TestSalud(t *testing.T) {
	router := servidor.NewRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/salud", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["estado"] != "ok" {
		t.Errorf(`body["estado"] = %q, want "ok"`, body["estado"])
	}
}

func TestUnknownRouteReturns404(t *testing.T) {
	router := servidor.NewRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/no-existe", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
