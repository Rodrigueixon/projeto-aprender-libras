package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/auth"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/database"
	httpapi "github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func makeJWT(t *testing.T, secret, sub, email, name string) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":   sub,
		"email": email,
		"aud":   "authenticated",
		"exp":   time.Now().Add(time.Hour).Unix(),
		"user_metadata": map[string]any{
			"full_name": name,
		},
	})
	signed, err := tok.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("falha ao gerar JWT de teste: %v", err)
	}
	return signed
}

func doJSON(t *testing.T, router http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("falha ao serializar body: %v", err)
		}
		buf = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestFullAPILifecycle_RealPostgres(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		t.Skip("DATABASE_URL não definida; pulando teste E2E de banco real")
	}

	const jwtSecret = "integration-test-jwt-secret"
	cfg := newTestConfig()
	cfg.DatabaseURL = dbURL
	cfg.DBMaxConns = 4
	cfg.DBMinConns = 1
	cfg.DBMaxConnLife = 5 * time.Minute
	cfg.DBMaxConnIdle = 1 * time.Minute
	cfg.SupabaseJWTSecret = jwtSecret
	cfg.SupabaseAudience = "authenticated"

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

	runSuffix := uuid.New().String()[:8]
	adminSub := "auth-admin-" + runSuffix
	studentSub := "auth-student-" + runSuffix
	adminToken := makeJWT(t, jwtSecret, adminSub, "admin-"+runSuffix+"@sinaliza.edu", "Admin Teste")
	studentToken := makeJWT(t, jwtSecret, studentSub, "student-"+runSuffix+"@sinaliza.edu", "Estudante Teste")

	// 1. Sem token deve retornar 401
	if rec := doJSON(t, router, http.MethodGet, "/api/v1/me", "", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("esperava 401 sem token, obteve %d", rec.Code)
	}

	// 2. Provisiona admin e estudante via GET /api/v1/me e promove admin no banco
	recAdminMe := doJSON(t, router, http.MethodGet, "/api/v1/me", adminToken, nil)
	if recAdminMe.Code != http.StatusOK {
		t.Fatalf("GET /me admin falhou: %d %s", recAdminMe.Code, recAdminMe.Body.String())
	}
	var adminMe struct {
		ID uuid.UUID `json:"id"`
	}
	_ = json.Unmarshal(recAdminMe.Body.Bytes(), &adminMe)
	if _, err := db.Pool.Exec(ctx, `UPDATE users SET role = 'admin' WHERE id = $1`, adminMe.ID); err != nil {
		t.Fatalf("falha ao promover admin no teste: %v", err)
	}

	recStudentMe := doJSON(t, router, http.MethodGet, "/api/v1/me", studentToken, nil)
	if recStudentMe.Code != http.StatusOK {
		t.Fatalf("GET /me student falhou: %d %s", recStudentMe.Code, recStudentMe.Body.String())
	}

	// Limpeza ao final do teste
	defer func() {
		_, _ = db.Pool.Exec(ctx, `DELETE FROM courses WHERE slug = $1`, "libras-test-"+runSuffix)
		_, _ = db.Pool.Exec(ctx, `DELETE FROM users WHERE auth_subject_id IN ($1, $2)`, adminSub, studentSub)
	}()

	// 3. Estudante não pode criar curso (RBAC -> 403)
	recForbidden := doJSON(t, router, http.MethodPost, "/api/v1/content/courses", studentToken, map[string]any{
		"slug": "blocked", "title": "Blocked", "language_code": "libras", "level": "A1",
	})
	if recForbidden.Code != http.StatusForbidden {
		t.Fatalf("esperava 403 para estudante em /content/courses, obteve %d", recForbidden.Code)
	}

	// 4. Admin cria curso, unidade, 2 lições, entrada de dicionário Libras, mídia e exercício
	recCourse := doJSON(t, router, http.MethodPost, "/api/v1/content/courses", adminToken, map[string]any{
		"slug":          "libras-test-" + runSuffix,
		"title":         "Libras Fundamentos Teste",
		"description":   "Curso de teste de integração.",
		"language_code": "libras",
		"level":         "A1",
	})
	if recCourse.Code != http.StatusCreated {
		t.Fatalf("criar curso falhou: %d %s", recCourse.Code, recCourse.Body.String())
	}
	var createdCourse struct {
		ID uuid.UUID `json:"id"`
	}
	_ = json.Unmarshal(recCourse.Body.Bytes(), &createdCourse)

	// Publicação direta a partir de rascunho deve ser bloqueada (422)
	recBadPub := doJSON(t, router, http.MethodPost, "/api/v1/content/course/"+createdCourse.ID.String()+"/publish", adminToken, nil)
	if recBadPub.Code != http.StatusUnprocessableEntity {
		t.Fatalf("esperava 422 ao publicar curso em rascunho, obteve %d", recBadPub.Code)
	}

	recUnit := doJSON(t, router, http.MethodPost, "/api/v1/content/courses/"+createdCourse.ID.String()+"/units", adminToken, map[string]any{
		"title": "Unidade 1", "description": "Fundamentos", "display_order": 1,
	})
	if recUnit.Code != http.StatusCreated {
		t.Fatalf("criar unidade falhou: %d %s", recUnit.Code, recUnit.Body.String())
	}
	var createdUnit struct {
		ID uuid.UUID `json:"id"`
	}
	_ = json.Unmarshal(recUnit.Body.Bytes(), &createdUnit)

	recL1 := doJSON(t, router, http.MethodPost, "/api/v1/content/units/"+createdUnit.ID.String()+"/lessons", adminToken, map[string]any{
		"title": "Lição 1", "description": "Primeira lição", "display_order": 1,
	})
	var l1 struct {
		ID uuid.UUID `json:"id"`
	}
	_ = json.Unmarshal(recL1.Body.Bytes(), &l1)

	recL2 := doJSON(t, router, http.MethodPost, "/api/v1/content/units/"+createdUnit.ID.String()+"/lessons", adminToken, map[string]any{
		"title": "Lição 2", "description": "Segunda lição", "display_order": 2,
	})
	var l2 struct {
		ID uuid.UUID `json:"id"`
	}
	_ = json.Unmarshal(recL2.Body.Bytes(), &l2)

	recDict := doJSON(t, router, http.MethodPost, "/api/v1/content/dictionary", adminToken, map[string]any{
		"course_id":        createdCourse.ID,
		"canonical_key":    "OI-" + runSuffix,
		"term_pt":          "Oi",
		"category":         "saudacoes",
		"usage_context":    "Cumprimento informal inicial.",
		"source_reference": "Referência institucional de teste",
		"libras": map[string]any{
			"gloss":                  "OI",
			"hand_configuration":     "I",
			"point_of_articulation":  "espaco_neutro",
			"movement_type":          "circular",
			"palm_orientation":       "para_fora",
			"non_manual_expressions": "expressao_receptiva",
		},
	})
	if recDict.Code != http.StatusCreated {
		t.Fatalf("criar dicionário falhou: %d %s", recDict.Code, recDict.Body.String())
	}
	var dictEntry struct {
		ID uuid.UUID `json:"id"`
	}
	_ = json.Unmarshal(recDict.Body.Bytes(), &dictEntry)

	recMedia := doJSON(t, router, http.MethodPost, "/api/v1/content/media", adminToken, map[string]any{
		"course_id":           createdCourse.ID,
		"dictionary_entry_id": dictEntry.ID,
		"media_type":          "video",
		"angle":               "front",
		"storage_key":         "tests/oi-" + runSuffix + ".webm",
		"public_url":          "https://media.sinaliza.local/tests/oi.webm",
		"mime_type":           "video/webm",
		"size_bytes":          524288,
		"signaler_credit":     "Sinalizador Teste",
		"license_type":        "CC-BY-4.0",
		"consent_reference":   "TERMO-001",
	})
	if recMedia.Code != http.StatusCreated {
		t.Fatalf("registrar mídia falhou: %d %s", recMedia.Code, recMedia.Body.String())
	}
	var mediaAsset struct {
		ID uuid.UUID `json:"id"`
	}
	_ = json.Unmarshal(recMedia.Body.Bytes(), &mediaAsset)

	opt1 := "Oi"
	opt2 := "Tchau"
	recEx := doJSON(t, router, http.MethodPost, "/api/v1/content/lessons/"+l1.ID.String()+"/exercises", adminToken, map[string]any{
		"dictionary_entry_id": dictEntry.ID,
		"media_asset_id":      mediaAsset.ID,
		"exercise_type":       "sign_recognition",
		"prompt":              "Qual o significado deste sinal?",
		"show_gloss_hint":     false,
		"display_order":       1,
		"options": []map[string]any{
			{"option_text": opt1, "is_correct": true, "feedback_explanation": "Correto: sinal usado como cumprimento inicial.", "display_order": 1},
			{"option_text": opt2, "is_correct": false, "feedback_explanation": "Incorreto: este sinal não representa despedida.", "display_order": 2},
		},
	})
	if recEx.Code != http.StatusCreated {
		t.Fatalf("criar exercício falhou: %d %s", recEx.Code, recEx.Body.String())
	}
	var createdEx struct {
		ID uuid.UUID `json:"id"`
	}
	_ = json.Unmarshal(recEx.Body.Bytes(), &createdEx)

	// 5. Executa fluxo editorial completo: rascunho -> em_revisao -> validado -> publicado
	publishEntity := func(entityType string, id uuid.UUID) {
		if r := doJSON(t, router, http.MethodPost, "/api/v1/content/"+entityType+"/"+id.String()+"/submit-review", adminToken, nil); r.Code != http.StatusOK {
			t.Fatalf("submit-review %s falhou: %d %s", entityType, r.Code, r.Body.String())
		}
		if r := doJSON(t, router, http.MethodPost, "/api/v1/content/"+entityType+"/"+id.String()+"/validate", adminToken, map[string]any{
			"approved":     true,
			"validated_by": "Equipe Letras-Libras Teste",
		}); r.Code != http.StatusOK {
			t.Fatalf("validate %s falhou: %d %s", entityType, r.Code, r.Body.String())
		}
		if r := doJSON(t, router, http.MethodPost, "/api/v1/content/"+entityType+"/"+id.String()+"/publish", adminToken, nil); r.Code != http.StatusOK {
			t.Fatalf("publish %s falhou: %d %s", entityType, r.Code, r.Body.String())
		}
	}

	publishEntity("course", createdCourse.ID)
	publishEntity("unit", createdUnit.ID)
	publishEntity("lesson", l1.ID)
	publishEntity("lesson", l2.ID)
	publishEntity("dictionary_entry", dictEntry.ID)

	// 6. Estudante se matricula, carrega exercícios e verifica ausência de vazamento de is_correct e gloss
	if r := doJSON(t, router, http.MethodPost, "/api/v1/courses/"+createdCourse.ID.String()+"/enroll", studentToken, nil); r.Code != http.StatusCreated {
		t.Fatalf("matrícula falhou: %d %s", r.Code, r.Body.String())
	}

	// Lição 2 ainda bloqueada (403)
	if r := doJSON(t, router, http.MethodGet, "/api/v1/lessons/"+l2.ID.String(), studentToken, nil); r.Code != http.StatusForbidden {
		t.Fatalf("esperava 403 para lição 2 bloqueada, obteve %d", r.Code)
	}

	recExList := doJSON(t, router, http.MethodGet, "/api/v1/lessons/"+l1.ID.String()+"/exercises", studentToken, nil)
	if recExList.Code != http.StatusOK {
		t.Fatalf("listar exercícios falhou: %d %s", recExList.Code, recExList.Body.String())
	}
	if strings.Contains(recExList.Body.String(), "is_correct") {
		t.Fatal("FALHA DE SEGURANÇA PEDAGÓGICA: GET /exercises vazou is_correct")
	}
	if strings.Contains(recExList.Body.String(), `"sign_gloss":"OI"`) {
		t.Fatal("FALHA DE SEGURANÇA PEDAGÓGICA: GET /exercises vazou sign_gloss com show_gloss_hint=false")
	}

	var exList struct {
		Items []struct {
			ID      uuid.UUID `json:"id"`
			Options []struct {
				ID         uuid.UUID `json:"id"`
				OptionText string    `json:"option_text"`
			} `json:"options"`
		} `json:"items"`
	}
	_ = json.Unmarshal(recExList.Body.Bytes(), &exList)
	if len(exList.Items) != 1 || len(exList.Items[0].Options) != 2 {
		t.Fatalf("exercícios inesperados: %s", recExList.Body.String())
	}

	// 7. Estudante responde corretamente e conclui a Lição 1 -> deve desbloquear Lição 2 e agendar SRS
	correctOptID := exList.Items[0].Options[0].ID
	recAttempt := doJSON(t, router, http.MethodPost, "/api/v1/lessons/"+l1.ID.String()+"/exercises/"+createdEx.ID.String()+"/attempts", studentToken, map[string]any{
		"selected_option_id": correctOptID,
		"response_time_ms":   1200,
	})
	if recAttempt.Code != http.StatusCreated {
		t.Fatalf("attempt falhou: %d %s", recAttempt.Code, recAttempt.Body.String())
	}

	recComplete := doJSON(t, router, http.MethodPost, "/api/v1/lessons/"+l1.ID.String()+"/complete", studentToken, nil)
	if recComplete.Code != http.StatusOK {
		t.Fatalf("complete falhou: %d %s", recComplete.Code, recComplete.Body.String())
	}
	var comp struct {
		Passed           bool       `json:"passed"`
		NextLessonID     *uuid.UUID `json:"next_lesson_id"`
		ScheduledReviews int        `json:"scheduled_reviews"`
	}
	_ = json.Unmarshal(recComplete.Body.Bytes(), &comp)
	if !comp.Passed || comp.NextLessonID == nil || *comp.NextLessonID != l2.ID || comp.ScheduledReviews != 1 {
		t.Fatalf("resultado de conclusão inesperado: %+v", comp)
	}

	// Lição 2 agora desbloqueada!
	if r := doJSON(t, router, http.MethodGet, "/api/v1/lessons/"+l2.ID.String(), studentToken, nil); r.Code != http.StatusOK {
		t.Fatalf("esperava 200 para lição 2 desbloqueada, obteve %d", r.Code)
	}

	// 8. Dicionário, Progresso e Revisão Espaçada (SRS)
	if r := doJSON(t, router, http.MethodGet, "/api/v1/dictionary?q=Oi", studentToken, nil); r.Code != http.StatusOK {
		t.Fatalf("busca no dicionário falhou: %d", r.Code)
	}
	if r := doJSON(t, router, http.MethodGet, "/api/v1/dictionary/"+dictEntry.ID.String(), studentToken, nil); r.Code != http.StatusOK {
		t.Fatalf("detalhe do dicionário falhou: %d", r.Code)
	}
	if r := doJSON(t, router, http.MethodGet, "/api/v1/progress", studentToken, nil); r.Code != http.StatusOK {
		t.Fatalf("progress summary falhou: %d", r.Code)
	}
	if r := doJSON(t, router, http.MethodGet, "/api/v1/reviews/due", studentToken, nil); r.Code != http.StatusOK {
		t.Fatalf("reviews due falhou: %d", r.Code)
	}
	if r := doJSON(t, router, http.MethodPost, "/api/v1/reviews/"+dictEntry.ID.String()+"/submit", studentToken, map[string]any{
		"is_correct": true,
	}); r.Code != http.StatusOK {
		t.Fatalf("review submit falhou: %d %s", r.Code, r.Body.String())
	}
}
