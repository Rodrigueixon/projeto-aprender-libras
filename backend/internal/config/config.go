package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config centraliza todas as configurações operacionais do serviço Go.
type Config struct {
	AppEnv     string
	AppVersion string
	GitCommit  string
	Port       int
	LogLevel   string

	HTTPReadTimeout     time.Duration
	HTTPWriteTimeout    time.Duration
	HTTPIdleTimeout     time.Duration
	HTTPShutdownTimeout time.Duration

	DatabaseURL   string
	DBMaxConns    int32
	DBMinConns    int32
	DBMaxConnLife time.Duration
	DBMaxConnIdle time.Duration

	CORSAllowedOrigins []string

	// Identidade (Supabase Auth JWT — ADR-002)
	SupabaseJWKSURL   string
	SupabaseJWTSecret string
	SupabaseIssuer    string
	SupabaseAudience  string
}

// Load lê e valida as variáveis de ambiente (fail-fast em configurações inválidas).
func Load() (Config, error) {
	return LoadFromLookup(os.LookupEnv)
}

// LoadFromLookup permite testar o carregamento de configuração sem mutar o ambiente global.
func LoadFromLookup(lookup func(string) (string, bool)) (Config, error) {
	var errs []error

	getString := func(key, fallback string) string {
		if v, ok := lookup(key); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
		return fallback
	}

	getInt := func(key string, fallback int) int {
		raw, ok := lookup(key)
		if !ok || strings.TrimSpace(raw) == "" {
			return fallback
		}
		val, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil {
			errs = append(errs, fmt.Errorf("%s inválido: %w", key, err))
			return fallback
		}
		return val
	}

	getDuration := func(key string, fallback time.Duration) time.Duration {
		raw, ok := lookup(key)
		if !ok || strings.TrimSpace(raw) == "" {
			return fallback
		}
		val, err := time.ParseDuration(strings.TrimSpace(raw))
		if err != nil || val <= 0 {
			errs = append(errs, fmt.Errorf("%s deve ser uma duração positiva válida", key))
			return fallback
		}
		return val
	}

	cfg := Config{
		AppEnv:              getString("APP_ENV", "development"),
		AppVersion:          getString("APP_VERSION", "0.1.0-dev"),
		GitCommit:           getString("GIT_COMMIT", "local"),
		Port:                getInt("PORT", 8080),
		LogLevel:            strings.ToLower(getString("LOG_LEVEL", "info")),
		HTTPReadTimeout:     getDuration("HTTP_READ_TIMEOUT", 10*time.Second),
		HTTPWriteTimeout:    getDuration("HTTP_WRITE_TIMEOUT", 15*time.Second),
		HTTPIdleTimeout:     getDuration("HTTP_IDLE_TIMEOUT", 60*time.Second),
		HTTPShutdownTimeout: getDuration("HTTP_SHUTDOWN_TIMEOUT", 15*time.Second),
		DatabaseURL:         getString("DATABASE_URL", ""),
		DBMaxConns:          int32(getInt("DB_MAX_CONNS", 10)),
		DBMinConns:          int32(getInt("DB_MIN_CONNS", 2)),
		DBMaxConnLife:       getDuration("DB_MAX_CONN_LIFETIME", 30*time.Minute),
		DBMaxConnIdle:       getDuration("DB_MAX_CONN_IDLE_TIME", 5*time.Minute),
		SupabaseJWKSURL:     getString("SUPABASE_JWKS_URL", ""),
		SupabaseJWTSecret:   getString("SUPABASE_JWT_SECRET", ""),
		SupabaseIssuer:      getString("SUPABASE_ISSUER", ""),
		SupabaseAudience:    getString("SUPABASE_AUDIENCE", "authenticated"),
	}

	rawOrigins := getString("CORS_ALLOWED_ORIGINS", "http://localhost:3000")
	for _, part := range strings.Split(rawOrigins, ",") {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			cfg.CORSAllowedOrigins = append(cfg.CORSAllowedOrigins, trimmed)
		}
	}

	switch cfg.AppEnv {
	case "development", "staging", "production":
	default:
		errs = append(errs, fmt.Errorf("APP_ENV inválido: %q (permitidos: development, staging, production)", cfg.AppEnv))
	}

	switch cfg.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		errs = append(errs, fmt.Errorf("LOG_LEVEL inválido: %q (permitidos: debug, info, warn, error)", cfg.LogLevel))
	}

	if cfg.Port < 1 || cfg.Port > 65535 {
		errs = append(errs, fmt.Errorf("PORT fora do intervalo válido (1-65535): %d", cfg.Port))
	}

	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL é obrigatória"))
	}

	if cfg.DBMaxConns < 1 {
		errs = append(errs, fmt.Errorf("DB_MAX_CONNS deve ser >= 1 (recebido: %d)", cfg.DBMaxConns))
	}
	if cfg.DBMinConns < 0 || cfg.DBMinConns > cfg.DBMaxConns {
		errs = append(errs, fmt.Errorf("DB_MIN_CONNS (%d) deve estar entre 0 e DB_MAX_CONNS (%d)", cfg.DBMinConns, cfg.DBMaxConns))
	}

	if cfg.AppEnv == "production" {
		for _, origin := range cfg.CORSAllowedOrigins {
			if origin == "*" {
				errs = append(errs, errors.New("CORS_ALLOWED_ORIGINS não pode conter '*' em produção"))
			}
		}
	}

	if len(errs) > 0 {
		return Config{}, errors.Join(errs...)
	}

	return cfg, nil
}

// Address retorna o endereço de escuta HTTP formatado.
func (c Config) Address() string {
	return fmt.Sprintf(":%d", c.Port)
}
