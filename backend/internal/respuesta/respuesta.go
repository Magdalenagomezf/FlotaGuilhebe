// Package respuesta writes the API's JSON responses.
package respuesta

import (
	"encoding/json"
	"net/http"
)

// JSON writes v as the response body with the given status.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Error writes {"error": mensaje} with the given status.
func Error(w http.ResponseWriter, status int, mensaje string) {
	JSON(w, status, map[string]string{"error": mensaje})
}
