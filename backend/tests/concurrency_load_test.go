package tests

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/auth"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/database"
	httpapi "github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/middleware"
	"github.com/google/uuid"
)

func TestRateLimiterBlocksExcessRequests(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	rl := middleware.NewRateLimiter(ctx, 3, time.Minute)
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	router := httpapi.NewRouter(httpapi.Dependencies{
		Config:           newTestConfig(),
		Logger:           logger,
		ReadinessChecker: stubChecker{err: nil},
		RateLimiter:      rl,
	})

	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		req.RemoteAddr = "192.0.2.10:12345"
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("requisição %d retornou %d, esperava 200", i+1, rec.Code)
		}
	}

	req4 := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req4.RemoteAddr = "192.0.2.10:12345"
	rec4 := httptest.NewRecorder()
	router.ServeHTTP(rec4, req4)
	if rec4.Code != http.StatusTooManyRequests {
		t.Fatalf("4a requisição retornou %d, esperava 429", rec4.Code)
	}
}

func TestCrossInstructorAuthorizationBlocked_RealPostgres(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		t.Skip("DATABASE_URL não definida; pulando teste de permissão cruzada")
	}

	const jwtSecret = "perm-test-secret"
	cfg := newTestConfig()
	cfg.DatabaseURL = dbURL
	cfg.DBMaxConns = 4
	cfg.DBMinConns = 1
	cfg.DBMaxConnLife = 5 * time.Minute
	cfg.DBMaxConnIdle = 1 * time.Minute

	ctx := context.Background()
	db, err := database.New(ctx, cfg)
	if err != nil {
		t.Fatalf("falha ao conectar PostgreSQL: %v", err)
	}
	defer db.Close()

	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	router := httpapi.NewRouter(httpapi.Dependencies{
		Config:       cfg,
		Logger:       logger,
		DB:           db,
		AuthVerifier: auth.NewJWTVerifier("", jwtSecret, "", "authenticated"),
	})

	suffix := uuid.New().String()[:8]
	subA := "inst-a-" + suffix
	subB := "inst-b-" + suffix
	tokA := makeJWT(t, jwtSecret, subA, "insta-"+suffix+"@sinaliza.edu", "Instrutor A")
	tokB := makeJWT(t, jwtSecret, subB, "instb-"+suffix+"@sinaliza.edu", "Instrutor B")

	// Provisiona ambos e promove a instructor
	doJSON(t, router, http.MethodGet, "/api/v1/me", tokA, nil)
	doJSON(t, router, http.MethodGet, "/api/v1/me", tokB, nil)
	_, _ = db.Pool.Exec(ctx, `UPDATE users SET role = 'instructor' WHERE auth_subject_id IN ($1, $2)`, subA, subB)

	defer func() {
		_, _ = db.Pool.Exec(ctx, `DELETE FROM courses WHERE slug = $1`, "inst-a-course-"+suffix)
		_, _ = db.Pool.Exec(ctx, `DELETE FROM users WHERE auth_subject_id IN ($1, $2)`, subA, subB)
	}()

	// Instrutor A cria curso
	recCreate := doJSON(t, router, http.MethodPost, "/api/v1/content/courses", tokA, map[string]any{
		"slug": "inst-a-course-" + suffix, "title": "Curso A", "description": "Desc", "language_code": "libras", "level": "A1",
	})
	if recCreate.Code != http.StatusCreated {
		t.Fatalf("Instrutor A deveria criar curso, obteve %d", recCreate.Code)
	}
	var created struct {
		ID uuid.UUID `json:"id"`
	}
	_ = json.Unmarshal(recCreate.Body.Bytes(), &created)

	// Instrutor B NÃO pode editar nem submeter à revisão nem arquivar o curso do Instrutor A (403)
	if rec := doJSON(t, router, http.MethodPut, "/api/v1/content/courses/"+created.ID.String(), tokB, map[string]any{
		"slug": "inst-a-course-" + suffix, "title": "Invasão", "description": "Desc", "language_code": "libras", "level": "A1",
	}); rec.Code != http.StatusForbidden {
		t.Fatalf("esperava 403 ao Instrutor B editar curso de A, obteve %d", rec.Code)
	}

	if rec := doJSON(t, router, http.MethodPost, "/api/v1/content/course/"+created.ID.String()+"/submit-review", tokB, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("esperava 403 ao Instrutor B submeter curso de A, obteve %d", rec.Code)
	}

	if rec := doJSON(t, router, http.MethodPost, "/api/v1/content/course/"+created.ID.String()+"/archive", tokB, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("esperava 403 ao Instrutor B arquivar curso de A, obteve %d", rec.Code)
	}
}

func TestProportionalConcurrencyAndLoad_RealPostgres(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		t.Skip("DATABASE_URL não definida; pulando teste de carga proporcional")
	}

	cfg := newTestConfig()
	cfg.DatabaseURL = dbURL
	cfg.DBMaxConns = 10
	cfg.DBMinConns = 2
	cfg.DBMaxConnLife = 5 * time.Minute
	cfg.DBMaxConnIdle = 1 * time.Minute

	ctx := context.Background()
	db, err := database.New(ctx, cfg)
	if err != nil {
		t.Fatalf("falha ao conectar PostgreSQL: %v", err)
	}
	defer db.Close()

	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	router := httpapi.NewRouter(httpapi.Dependencies{
		Config:           cfg,
		Logger:           logger,
		DB:               db,
		ReadinessChecker: db,
	})
	ts := httptest.NewServer(router)
	defer ts.Close()

	const workers = 20
	const requestsPerWorker = 10
	const totalRequests = workers * requestsPerWorker

	var failed atomic.Int64
	latencies := make([]time.Duration, totalRequests)
	var wg sync.WaitGroup

	client := &http.Client{Timeout: 5 * time.Second}

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for i := 0; i < requestsPerWorker; i++ {
				idx := workerID*requestsPerWorker + i
				start := time.Now()
				resp, err := client.Get(ts.URL + "/api/v1/courses?page=1&page_size=20")
				latencies[idx] = time.Since(start)
				if err != nil || resp.StatusCode != http.StatusOK {
					failed.Add(1)
				}
				if resp != nil {
					_, _ = io.Copy(io.Discard, resp.Body)
					_ = resp.Body.Close()
				}
			}
		}(w)
	}

	wg.Wait()

	if f := failed.Load(); f > 0 {
		t.Fatalf("teste de carga proporcional teve %d falhas em %d requisições", f, totalRequests)
	}

	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	p95 := latencies[int(float64(totalRequests)*0.95)]
	p99 := latencies[int(float64(totalRequests)*0.99)]
	t.Logf("Carga proporcional (%d reqs, %d workers): 0 falhas | p95=%v | p99=%v", totalRequests, workers, p95, p99)

	if p95 > 300*time.Millisecond {
		t.Fatalf("p95 excedeu o RNF-04 (300ms): obteve %v", p95)
	}
}
