package config_test

import (
	"testing"

	"github.com/Magdalenagomezf/FlotaGuilhebe/backend/internal/config"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name         string
		env          map[string]string
		wantAddr     string
		wantDBURL    string
		wantPassword string
		wantProxies  int
	}{
		{
			name:      "defaults when nothing is set",
			env:       map[string]string{"PORT": "", "DATABASE_URL": "", "APP_PASSWORD": "", "TRUSTED_PROXIES": ""},
			wantAddr:  ":8080",
			wantDBURL: "postgres://flota:flota@localhost:5433/flota?sslmode=disable",
		},
		{
			name:         "values from the environment win",
			env:          map[string]string{"PORT": "9000", "DATABASE_URL": "postgres://x@db/y", "APP_PASSWORD": "secreta", "TRUSTED_PROXIES": "1"},
			wantAddr:     ":9000",
			wantDBURL:    "postgres://x@db/y",
			wantPassword: "secreta",
			wantProxies:  1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			cfg, err := config.Load()
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if cfg.Addr != tt.wantAddr {
				t.Errorf("Addr = %q, want %q", cfg.Addr, tt.wantAddr)
			}
			if cfg.DatabaseURL != tt.wantDBURL {
				t.Errorf("DatabaseURL = %q, want %q", cfg.DatabaseURL, tt.wantDBURL)
			}
			if cfg.AppPassword != tt.wantPassword {
				t.Errorf("AppPassword = %q, want %q", cfg.AppPassword, tt.wantPassword)
			}
			if cfg.TrustedProxies != tt.wantProxies {
				t.Errorf("TrustedProxies = %d, want %d", cfg.TrustedProxies, tt.wantProxies)
			}
		})
	}
}

func TestLoadRejectsInvalidTrustedProxies(t *testing.T) {
	for _, v := range []string{"uno", "-1"} {
		t.Setenv("TRUSTED_PROXIES", v)
		if _, err := config.Load(); err == nil {
			t.Errorf("TRUSTED_PROXIES=%q must be an error", v)
		}
	}
}
