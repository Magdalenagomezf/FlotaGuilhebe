package servidor_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/Magdalenagomezf/FlotaGuilhebe/backend/internal/servidor"
)

// spa mimics a built frontend: an index.html plus a hashed asset.
var spa = fstest.MapFS{
	"index.html":           {Data: []byte("<html>app</html>")},
	"assets/index-abc.js":  {Data: []byte("console.log(1)")},
	"manifest.webmanifest": {Data: []byte(`{"name":"Flota"}`)},
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestSalud(t *testing.T) {
	rec := get(t, servidor.NewRouter(spa), "/api/v1/salud")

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

func TestUnknownAPIRouteReturns404(t *testing.T) {
	for _, path := range []string{"/api/v1/no-existe", "/api/v2/salud", "/api"} {
		t.Run(path, func(t *testing.T) {
			rec := get(t, servidor.NewRouter(spa), path)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
			}
			if body := rec.Body.String(); body != "404 page not found\n" {
				t.Errorf("body = %q, want the plain 404 text (never the app)", body)
			}
		})
	}
}

func TestServesFrontend(t *testing.T) {
	tests := []struct {
		name      string
		path      string
		wantBody  string
		wantCache string
	}{
		{"root serves the app", "/", "<html>app</html>", "no-cache"},
		{"client-side route falls back to the app", "/camiones/123", "<html>app</html>", "no-cache"},
		{"hashed asset is served and cached long", "/assets/index-abc.js", "console.log(1)", "public, max-age=31536000, immutable"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := get(t, servidor.NewRouter(spa), tt.path)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			body, _ := io.ReadAll(rec.Body)
			if string(body) != tt.wantBody {
				t.Errorf("body = %q, want %q", body, tt.wantBody)
			}
			if cc := rec.Header().Get("Cache-Control"); cc != tt.wantCache {
				t.Errorf("Cache-Control = %q, want %q", cc, tt.wantCache)
			}
		})
	}
}

func TestWithoutBuiltFrontend(t *testing.T) {
	// In local development the frontend runs on Vite, so nothing is embedded.
	rec := get(t, servidor.NewRouter(fstest.MapFS{}), "/")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestHeadRequestsAreAnswered(t *testing.T) {
	// Hosting health checks often use HEAD instead of GET.
	for _, path := range []string{"/api/v1/salud", "/", "/assets/index-abc.js"} {
		t.Run(path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			servidor.NewRouter(spa).ServeHTTP(rec, httptest.NewRequest(http.MethodHead, path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("HEAD %s status = %d, want %d", path, rec.Code, http.StatusOK)
			}
		})
	}
}

func TestManifestContentType(t *testing.T) {
	// Browsers need the right type to treat the app as installable (PWA).
	rec := get(t, servidor.NewRouter(spa), "/manifest.webmanifest")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/manifest+json" {
		t.Errorf("Content-Type = %q, want application/manifest+json", ct)
	}
}

func TestMissingAssetReturns404(t *testing.T) {
	// After a redeploy, a page from the previous build may ask for an old hashed
	// file. Answering with index.html would make the browser parse HTML as JS.
	rec := get(t, servidor.NewRouter(spa), "/assets/index-old.js")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	if body := rec.Body.String(); body == "<html>app</html>" {
		t.Errorf("missing asset must not fall back to the app")
	}
}
