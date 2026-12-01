package config

import (
	"strings"
	"testing"
)

func TestLoadFromLookup_FailsWhenMissingVariables(t *testing.T) {
	env := map[string]string{
		"PORT":    "8080",
		"APP_ENV": "development",
	}

	_, err := LoadFromLookup(func(key string) string { return env[key] })
	if err == nil {
		t.Fatal("expected error when DATABASE_URL and JWT_SECRET are missing, got nil")
	}
	if !strings.Contains(err.Error(), "DATABASE_URL") || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("expected error message to name missing keys, got %q", err.Error())
	}
}

func TestLoadFromLookup_SucceedsWithAllRequiredVariables(t *testing.T) {
	env := map[string]string{
		"PORT":         "8080",
		"APP_ENV":      "test",
		"DATABASE_URL": "postgres://localhost:5432/leetkob_test?sslmode=disable",
		"JWT_SECRET":   "test-only-non-secret",
	}

	cfg, err := LoadFromLookup(func(key string) string { return env[key] })
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != "8080" || cfg.AppEnv != "test" {
		t.Fatalf("unexpected config values: %+v", cfg)
	}
}
