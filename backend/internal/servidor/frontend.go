package servidor

import (
	"bytes"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"
)

// Go's built-in MIME table lacks the PWA manifest, and the distroless image
// has no /etc/mime.types to fall back on.
func init() {
	_ = mime.AddExtensionType(".webmanifest", "application/manifest+json")
}

// frontend serves the built single-page app. Existing files are served as is;
// any other path outside assets/ gets index.html so client-side routes work on reload.
// Files under assets/ have hashed names, so they can be cached for a year.
func frontend(files fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}

		data, err := readFile(files, name)
		if err != nil {
			// A missing hashed file is a real 404: serving index.html would make
			// the browser parse HTML as JS or CSS after a redeploy.
			if strings.HasPrefix(name, "assets/") {
				http.NotFound(w, r)
				return
			}
			name = "index.html"
			if data, err = readFile(files, name); err != nil {
				http.NotFound(w, r)
				return
			}
		}

		if strings.HasPrefix(name, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
	}
}

// readFile returns the file contents, failing for directories.
func readFile(files fs.FS, name string) ([]byte, error) {
	info, err := fs.Stat(files, name)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, fs.ErrNotExist
	}
	return fs.ReadFile(files, name)
}
