package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadFromLookup_SuccessDefaults(t *testing.T) {
	env := map[string]string{
		"DATABASE_URL": "postgres://sinaliza:pass@localhost:5432/sinaliza?sslmode=disable",
	}

	cfg, err := LoadFromLookup(func(k string) (string, bool) {
		v, ok := env[k]
		return v, ok
	})
	if err != nil {
		t.Fatalf("esperava sucesso, obteve erro: %v", err)
	}

	if cfg.AppEnv != "development" {
		t.Errorf("AppEnv = %q, esperava development", cfg.AppEnv)
	}
	if cfg.Port != 8080 {
		t.Errorf("Port = %d, esperava 8080", cfg.Port)
	}
	if cfg.HTTPReadTimeout != 10*time.Second {
		t.Errorf("HTTPReadTimeout = %v, esperava 10s", cfg.HTTPReadTimeout)
	}
	if len(cfg.CORSAllowedOrigins) != 1 || cfg.CORSAllowedOrigins[0] != "http://localhost:3000" {
		t.Errorf("CORSAllowedOrigins inesperado: %v", cfg.CORSAllowedOrigins)
	}
}

func TestLoadFromLookup_MissingDatabaseURL(t *testing.T) {
	_, err := LoadFromLookup(func(string) (string, bool) { return "", false })
	if err == nil {
		t.Fatal("esperava erro quando DATABASE_URL está ausente")
	}
	if !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Errorf("erro deveria mencionar DATABASE_URL, obteve: %v", err)
	}
}

func TestLoadFromLookup_ProductionRejectsWildcardCORS(t *testing.T) {
	env := map[string]string{
		"APP_ENV":              "production",
		"DATABASE_URL":         "postgres://sinaliza:pass@db.internal:5432/sinaliza?sslmode=require",
		"CORS_ALLOWED_ORIGINS": "*",
	}

	_, err := LoadFromLookup(func(k string) (string, bool) {
		v, ok := env[k]
		return v, ok
	})
	if err == nil {
		t.Fatal("esperava erro ao usar wildcard CORS em produção")
	}
}

func TestLoadFromLookup_InvalidValues(t *testing.T) {
	env := map[string]string{
		"APP_ENV":           "invalid",
		"PORT":              "99999",
		"LOG_LEVEL":         "verbose",
		"DATABASE_URL":      "postgres://localhost/db",
		"DB_MAX_CONNS":      "2",
		"DB_MIN_CONNS":      "5",
		"HTTP_READ_TIMEOUT": "-5s",
	}

	_, err := LoadFromLookup(func(k string) (string, bool) {
		v, ok := env[k]
		return v, ok
	})
	if err == nil {
		t.Fatal("esperava erro para configurações inválidas")
	}
}
