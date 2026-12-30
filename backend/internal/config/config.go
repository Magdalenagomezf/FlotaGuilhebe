// Package config reads the server configuration from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
)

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
	// TrustedProxies is how many proxies sit in front of the app
	// (TRUSTED_PROXIES, default 0). It decides which address counts as the client.
	TrustedProxies int
}

// Load builds a Config from the environment, falling back to local
// development defaults for any variable that is unset or empty.
func Load() (Config, error) {
	proxies, err := strconv.Atoi(getenv("TRUSTED_PROXIES", "0"))
	if err != nil || proxies < 0 {
		return Config{}, fmt.Errorf("TRUSTED_PROXIES must be 0 or a positive number, got %q", os.Getenv("TRUSTED_PROXIES"))
	}
	return Config{
		Addr:           ":" + getenv("PORT", "8080"),
		DatabaseURL:    getenv("DATABASE_URL", defaultDatabaseURL),
		AppPassword:    os.Getenv("APP_PASSWORD"),
		TrustedProxies: proxies,
	}, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
