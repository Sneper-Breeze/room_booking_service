package config_test

import (
	"os"
	"testing"

	"room-booking/internal/config"
)

func TestLoad_DefaultValues(t *testing.T) {
	os.Unsetenv("DATABASE_URL")
	os.Unsetenv("JWT_SECRET")
	os.Unsetenv("PORT")

	cfg := config.Load()

	if cfg.DatabaseURL != "postgres://postgres:postgres@localhost:5432/room_booking?sslmode=disable" {
		t.Errorf("Load() DatabaseURL = %v, want default", cfg.DatabaseURL)
	}

	if cfg.JWTSecret != "default-secret" {
		t.Errorf("Load() JWTSecret = %v, want 'default-secret'", cfg.JWTSecret)
	}

	if cfg.Port != "8080" {
		t.Errorf("Load() Port = %v, want '8080'", cfg.Port)
	}
}

func TestLoad_WithEnvValues(t *testing.T) {
	os.Setenv("DATABASE_URL", "custom-db-url")
	os.Setenv("JWT_SECRET", "custom-secret")
	os.Setenv("PORT", "9090")
	defer func() {
		os.Unsetenv("DATABASE_URL")
		os.Unsetenv("JWT_SECRET")
		os.Unsetenv("PORT")
	}()

	cfg := config.Load()

	if cfg.DatabaseURL != "custom-db-url" {
		t.Errorf("Load() DatabaseURL = %v, want 'custom-db-url'", cfg.DatabaseURL)
	}

	if cfg.JWTSecret != "custom-secret" {
		t.Errorf("Load() JWTSecret = %v, want 'custom-secret'", cfg.JWTSecret)
	}

	if cfg.Port != "9090" {
		t.Errorf("Load() Port = %v, want '9090'", cfg.Port)
	}
}
