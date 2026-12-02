package tests

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/config"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/database"
	httpapi "github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/handlers"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/response"
	"github.com/jackc/pgx/v5"
)

type stubChecker struct {
	err error
}

func (s stubChecker) Ping(context.Context) error {
	return s.err
}

func newTestConfig() config.Config {
	return config.Config{
		AppEnv:              "development",
		AppVersion:          "0.1.0-test",
		GitCommit:           "abc1234",
		Port:                8080,
		LogLevel:            "error",
		HTTPReadTimeout:     5 * time.Second,
		HTTPWriteTimeout:    5 * time.Second,
		HTTPIdleTimeout:     30 * time.Second,
		HTTPShutdownTimeout: 5 * time.Second,
		CORSAllowedOrigins:  []string{"http://localhost:3000"},
	}
}

func TestFoundationEndpoints(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	router := httpapi.NewRouter(httpapi.Dependencies{
		Config:           newTestConfig(),
		Logger:           logger,
		ReadinessChecker: stubChecker{err: nil},
	})
	ts := httptest.NewServer(router)
	defer ts.Close()

	t.Run("GET /healthz", func(t *testing.T) {
		resp, err := http.Get(ts.URL + "/healthz")
		if err != nil {
			t.Fatalf("erro na requisição: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, esperava 200", resp.StatusCode)
		}
		if resp.Header.Get("X-Request-ID") == "" {
			t.Error("esperava X-Request-ID na resposta")
		}
		if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
			t.Error("esperava cabeçalho de segurança X-Content-Type-Options")
		}
	})

	t.Run("GET /readyz healthy", func(t *testing.T) {
		resp, err := http.Get(ts.URL + "/readyz")
		if err != nil {
			t.Fatalf("erro na requisição: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, esperava 200", resp.StatusCode)
		}
	})

	t.Run("GET /api/v1/version", func(t *testing.T) {
		resp, err := http.Get(ts.URL + "/api/v1/version")
		if err != nil {
			t.Fatalf("erro na requisição: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, esperava 200", resp.StatusCode)
		}

		var info handlers.BuildInfo
		if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
			t.Fatalf("falha ao decodificar JSON: %v", err)
		}
		if info.Service != "sinaliza-api" || info.APIVersion != "v1" || info.Version != "0.1.0-test" {
			t.Fatalf("payload inesperado: %+v", info)
		}
	})

	t.Run("404 e 405 retornam RFC 7807", func(t *testing.T) {
		resp404, err := http.Get(ts.URL + "/api/v1/nao-existe")
		if err != nil {
			t.Fatalf("erro na requisição: %v", err)
		}
		defer resp404.Body.Close()

		if resp404.StatusCode != http.StatusNotFound {
			t.Fatalf("status = %d, esperava 404", resp404.StatusCode)
		}
		if !strings.HasPrefix(resp404.Header.Get("Content-Type"), "application/problem+json") {
			t.Fatalf("Content-Type = %q, esperava application/problem+json", resp404.Header.Get("Content-Type"))
		}

		resp405, err := http.Post(ts.URL+"/api/v1/version", "application/json", nil)
		if err != nil {
			t.Fatalf("erro na requisição: %v", err)
		}
		defer resp405.Body.Close()

		if resp405.StatusCode != http.StatusMethodNotAllowed {
			t.Fatalf("status = %d, esperava 405", resp405.StatusCode)
		}
	})
}

func TestReadyzReturns503WhenDatabaseDown(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	router := httpapi.NewRouter(httpapi.Dependencies{
		Config:           newTestConfig(),
		Logger:           logger,
		ReadinessChecker: stubChecker{err: errors.New("connection refused")},
	})

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, esperava 503", rec.Code)
	}

	var problem response.ProblemDetails
	if err := json.NewDecoder(rec.Body).Decode(&problem); err != nil {
		t.Fatalf("falha ao decodificar ProblemDetails: %v", err)
	}
	if problem.Status != http.StatusServiceUnavailable || problem.RequestID == "" {
		t.Fatalf("ProblemDetails inesperado: %+v", problem)
	}
}

func TestGracefulShutdown(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	router := httpapi.NewRouter(httpapi.Dependencies{
		Config:           newTestConfig(),
		Logger:           logger,
		ReadinessChecker: stubChecker{err: nil},
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("falha ao abrir listener: %v", err)
	}

	srv := &http.Server{Handler: router}
	done := make(chan error, 1)
	go func() {
		err := srv.Serve(ln)
		if errors.Is(err, http.ErrServerClosed) {
			done <- nil
			return
		}
		done <- err
	}()

	resp, err := http.Get("http://" + ln.Addr().String() + "/healthz")
	if err != nil {
		t.Fatalf("falha ao consultar servidor ativo: %v", err)
	}
	_ = resp.Body.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		t.Fatalf("falha no shutdown gracioso: %v", err)
	}

	if err := <-done; err != nil {
		t.Fatalf("erro inesperado após shutdown: %v", err)
	}
}

func TestPostgresIntegration_RealDatabase(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		t.Skip("DATABASE_URL não definida; pulando teste de integração com PostgreSQL real")
	}

	cfg := newTestConfig()
	cfg.DatabaseURL = dbURL
	cfg.DBMaxConns = 4
	cfg.DBMinConns = 1
	cfg.DBMaxConnLife = 5 * time.Minute
	cfg.DBMaxConnIdle = 1 * time.Minute

	ctx := context.Background()
	db, err := database.New(ctx, cfg)
	if err != nil {
		t.Fatalf("falha ao conectar ao PostgreSQL real: %v", err)
	}
	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		t.Fatalf("Ping falhou: %v", err)
	}

	err = db.WithTx(ctx, func(txCtx context.Context, tx pgx.Tx) error {
		var result int
		return tx.QueryRow(txCtx, "SELECT 1").Scan(&result)
	})
	if err != nil {
		t.Fatalf("WithTx falhou: %v", err)
	}

	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	router := httpapi.NewRouter(httpapi.Dependencies{
		Config:           cfg,
		Logger:           logger,
		ReadinessChecker: db,
	})
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /readyz com PostgreSQL real retornou %d (esperava 200): %s", rec.Code, rec.Body.String())
	}
}
