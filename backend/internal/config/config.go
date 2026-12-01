package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Port        string
	AppEnv      string
	DatabaseURL string
	JWTSecret   string
}

func LoadFromLookup(lookup func(string) string) (Config, error) {
	cfg := Config{
		Port:        strings.TrimSpace(lookup("PORT")),
		AppEnv:      strings.TrimSpace(lookup("APP_ENV")),
		DatabaseURL: strings.TrimSpace(lookup("DATABASE_URL")),
		JWTSecret:   strings.TrimSpace(lookup("JWT_SECRET")),
	}

	var missing []string
	if cfg.Port == "" {
		missing = append(missing, "PORT")
	}
	if cfg.AppEnv == "" {
		missing = append(missing, "APP_ENV")
	}
	if cfg.DatabaseURL == "" {
		missing = append(missing, "DATABASE_URL")
	}
	if cfg.JWTSecret == "" {
		missing = append(missing, "JWT_SECRET")
	}

	if len(missing) > 0 {
		return Config{}, fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}
	return cfg, nil
}

func Load() (Config, error) {
	return LoadFromLookup(os.Getenv)
}
