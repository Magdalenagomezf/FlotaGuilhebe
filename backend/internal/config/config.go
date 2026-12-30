// Package config reads the server configuration from environment variables.
package config

import "os"

const defaultDatabaseURL = "postgres://flota:flota@localhost:5433/flota?sslmode=disable"

// Config holds the settings the server needs to start.
type Config struct {
	// Addr is the listen address, built from PORT (default 8080).
	Addr string
	// DatabaseURL is the PostgreSQL connection string (DATABASE_URL).
	DatabaseURL string
	// AppPassword is the shared password that opens the app (APP_PASSWORD).
	// Empty keeps the one already stored in the database.
	AppPassword string
}

// Load builds a Config from the environment, falling back to local
// development defaults for any variable that is unset or empty.
func Load() Config {
	return Config{
		Addr:        ":" + getenv("PORT", "8080"),
		DatabaseURL: getenv("DATABASE_URL", defaultDatabaseURL),
		AppPassword: os.Getenv("APP_PASSWORD"),
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
