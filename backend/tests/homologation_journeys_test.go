package tests

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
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

func makeExpiredJWT(t *testing.T, secret, sub, email string) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":   sub,
		"email": email,
		"aud":   "authenticated",
		"exp":   time.Now().Add(-10 * time.Minute).Unix(),
	})
	signed, err := tok.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("falha ao gerar JWT expirado: %v", err)
	}
	return signed
}

// TestProductHomologation_Journeys1To4_RealPostgres simula as Jornadas 1, 2, 3 e 4
// do roteiro de homologação contra a API Go real e PostgreSQL 16 real.
func TestProductHomologation_Journeys1To4_RealPostgres(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		t.Skip("DATABASE_URL não definida; pulando homologação real")
	}

	const jwtSecret = "homologation-secret-key"
	cfg := newTestConfig()
	cfg.DatabaseURL = dbURL
	cfg.DBMaxConns = 6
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

	sfx := uuid.New().String()[:8]
	adminSub := "homolog-admin-" + sfx
	instASub := "homolog-inst-a-" + sfx
	instBSub := "homolog-inst-b-" + sfx
	stud1Sub := "homolog-stud-1-" + sfx
	stud2Sub := "homolog-stud-2-" + sfx

	adminTok := makeJWT(t, jwtSecret, adminSub, "admin-"+sfx+"@sinaliza.edu", "Admin Homolog")
	instATok := makeJWT(t, jwtSecret, instASub, "insta-"+sfx+"@sinaliza.edu", "Instrutor A")
	instBTok := makeJWT(t, jwtSecret, instBSub, "instb-"+sfx+"@sinaliza.edu", "Instrutor B")
	stud1Tok := makeJWT(t, jwtSecret, stud1Sub, "stud1-"+sfx+"@sinaliza.edu", "Estudante Um")
	stud2Tok := makeJWT(t, jwtSecret, stud2Sub, "stud2-"+sfx+"@sinaliza.edu", "Estudante Dois")

	// Provisiona contas via /api/v1/me e define papéis no banco
	for _, tok := range []string{adminTok, instATok, instBTok, stud1Tok, stud2Tok} {
		if r := doJSON(t, router, http.MethodGet, "/api/v1/me", tok, nil); r.Code != http.StatusOK {
			t.Fatalf("provisionamento falhou: %d %s", r.Code, r.Body.String())
		}
	}
	_, _ = db.Pool.Exec(ctx, `UPDATE users SET role = 'admin' WHERE auth_subject_id = $1`, adminSub)
	_, _ = db.Pool.Exec(ctx, `UPDATE users SET role = 'instructor' WHERE auth_subject_id IN ($1, $2)`, instASub, instBSub)

	courseSlug := "libras-homolog-" + sfx
	defer func() {
		_, _ = db.Pool.Exec(ctx, `DELETE FROM courses WHERE slug = $1`, courseSlug)
		_, _ = db.Pool.Exec(ctx, `DELETE FROM users WHERE auth_subject_id IN ($1, $2, $3, $4, $5)`,
			adminSub, instASub, instBTok, stud1Sub, stud2Sub)
		_, _ = db.Pool.Exec(ctx, `DELETE FROM users WHERE auth_subject_id = $1`, instBSub)
	}()

	// =========================================================================
	// JORNADA 3 — INSTRUTOR (Criar curso, unidade, lição, conteúdo, exercício, validar e publicar)
	// =========================================================================
	var courseID, unit1ID, unit2ID, l1ID, l2ID, dictID, mediaID, ex1ID, ex2ID uuid.UUID

	t.Run("Jornada_3_Instrutor_Fluxo_Editorial_Completo", func(t *testing.T) {
		rCourse := doJSON(t, router, http.MethodPost, "/api/v1/content/courses", instATok, map[string]any{
			"slug":          courseSlug,
			"title":         "Libras Fundamentos Homologação",
			"description":   "Curso completo de homologação.",
			"language_code": "libras",
			"level":         "A1",
			"objectives":    "Compreender saudações iniciais em Libras.",
		})
		if rCourse.Code != http.StatusCreated {
			t.Fatalf("criar curso falhou: %d %s", rCourse.Code, rCourse.Body.String())
		}
		_ = json.Unmarshal(rCourse.Body.Bytes(), &struct {
			ID *uuid.UUID `json:"id"`
		}{&courseID})

		rU1 := doJSON(t, router, http.MethodPost, "/api/v1/content/courses/"+courseID.String()+"/units", instATok, map[string]any{
			"title": "Unidade 1: Saudações", "description": "Primeiros contatos", "display_order": 1,
		})
		if rU1.Code != http.StatusCreated {
			t.Fatalf("criar unidade 1 falhou: %d", rU1.Code)
		}
		_ = json.Unmarshal(rU1.Body.Bytes(), &struct{ ID *uuid.UUID `json:"id"` }{&unit1ID})

		rU2 := doJSON(t, router, http.MethodPost, "/api/v1/content/courses/"+courseID.String()+"/units", instATok, map[string]any{
			"title": "Unidade 2: Identidade", "description": "Apresentação", "display_order": 2,
		})
		if rU2.Code != http.StatusCreated {
			t.Fatalf("criar unidade 2 falhou: %d", rU2.Code)
		}
		_ = json.Unmarshal(rU2.Body.Bytes(), &struct{ ID *uuid.UUID `json:"id"` }{&unit2ID})

		rL1 := doJSON(t, router, http.MethodPost, "/api/v1/content/units/"+unit1ID.String()+"/lessons", instATok, map[string]any{
			"title": "Lição 1: Oi e Tudo Bem", "description": "Cumprimentos", "introduction": "Observe mãos e expressão facial.", "display_order": 1,
		})
		_ = json.Unmarshal(rL1.Body.Bytes(), &struct{ ID *uuid.UUID `json:"id"` }{&l1ID})

		rL2 := doJSON(t, router, http.MethodPost, "/api/v1/content/units/"+unit2ID.String()+"/lessons", instATok, map[string]any{
			"title": "Lição 2: Meu Nome", "description": "Apresentação pessoal", "display_order": 1,
		})
		_ = json.Unmarshal(rL2.Body.Bytes(), &struct{ ID *uuid.UUID `json:"id"` }{&l2ID})

		rDict := doJSON(t, router, http.MethodPost, "/api/v1/content/dictionary", instATok, map[string]any{
			"course_id":        courseID,
			"canonical_key":    "BOM-DIA-" + sfx,
			"term_pt":          "Bom dia",
			"category":         "saudacoes",
			"usage_context":    "Cumprimento no período da manhã.",
			"source_reference": "Corpus Homologação",
			"libras": map[string]any{
				"gloss":                  "BOM-DIA",
				"hand_configuration":     "B",
				"point_of_articulation":  "boca_espaco_neutro",
				"movement_type":          "abertura_frontal",
				"palm_orientation":       "para_frente",
				"non_manual_expressions": "expressao_receptiva",
			},
		})
		if rDict.Code != http.StatusCreated {
			t.Fatalf("criar dicionário falhou: %d %s", rDict.Code, rDict.Body.String())
		}
		_ = json.Unmarshal(rDict.Body.Bytes(), &struct{ ID *uuid.UUID `json:"id"` }{&dictID})

		rMedia := doJSON(t, router, http.MethodPost, "/api/v1/content/media", instATok, map[string]any{
			"course_id":           courseID,
			"dictionary_entry_id": dictID,
			"media_type":          "video",
			"angle":               "front",
			"storage_key":         "homolog/bom-dia-" + sfx + ".webm",
			"public_url":          "https://media.sinaliza.local/homolog/bom-dia.webm",
			"mime_type":           "video/webm",
			"size_bytes":          400000,
			"signaler_credit":     "Instrutor Surdo Homolog",
			"license_type":        "CC-BY-4.0",
			"consent_reference":   "CESSAO-HOMOLOG-01",
		})
		if rMedia.Code != http.StatusCreated {
			t.Fatalf("registrar mídia falhou: %d %s", rMedia.Code, rMedia.Body.String())
		}
		_ = json.Unmarshal(rMedia.Body.Bytes(), &struct{ ID *uuid.UUID `json:"id"` }{&mediaID})

		// Cria 2 exercícios na Lição 1 (para testar saída no meio e retomada!)
		rEx1 := doJSON(t, router, http.MethodPost, "/api/v1/content/lessons/"+l1ID.String()+"/exercises", instATok, map[string]any{
			"dictionary_entry_id": dictID,
			"media_asset_id":      mediaID,
			"exercise_type":       "sign_recognition",
			"prompt":              "Qual o significado deste sinal?",
			"show_gloss_hint":     false,
			"display_order":       1,
			"options": []map[string]any{
				{"option_text": "Bom dia", "is_correct": true, "feedback_explanation": "Correto: sinal de saudação matinal.", "display_order": 1},
				{"option_text": "Boa noite", "is_correct": false, "feedback_explanation": "Incorreto: boa noite usa outra configuração e movimento.", "display_order": 2},
			},
		})
		if rEx1.Code != http.StatusCreated {
			t.Fatalf("criar ex1 falhou: %d", rEx1.Code)
		}
		_ = json.Unmarshal(rEx1.Body.Bytes(), &struct{ ID *uuid.UUID `json:"id"` }{&ex1ID})

		rEx2 := doJSON(t, router, http.MethodPost, "/api/v1/content/lessons/"+l1ID.String()+"/exercises", instATok, map[string]any{
			"dictionary_entry_id": dictID,
			"exercise_type":       "structure_ordering",
			"prompt":              "Ordene a estrutura em Libras para perguntar o nome:",
			"display_order":       2,
			"config": map[string]any{
				"tokens":             []string{"SEU", "NOME", "QUAL?"},
				"accepted_orders":    [][]string{{"SEU", "NOME", "QUAL?"}},
				"feedback_correct":   "Correto: em Libras o pronome interrogativo vai ao final.",
				"feedback_incorrect": "Observe que em Libras a pergunta costuma finalizar com QUAL?.",
			},
		})
		if rEx2.Code != http.StatusCreated {
			t.Fatalf("criar ex2 falhou: %d %s", rEx2.Code, rEx2.Body.String())
		}
		_ = json.Unmarshal(rEx2.Body.Bytes(), &struct{ ID *uuid.UUID `json:"id"` }{&ex2ID})

		// Submete à revisão, Admin aprova validação e Instrutor publica
		for _, item := range []struct {
			t  string
			id uuid.UUID
		}{
			{"course", courseID},
			{"unit", unit1ID},
			{"unit", unit2ID},
			{"lesson", l1ID},
			{"lesson", l2ID},
			{"dictionary_entry", dictID},
		} {
			if r := doJSON(t, router, http.MethodPost, "/api/v1/content/"+item.t+"/"+item.id.String()+"/submit-review", instATok, nil); r.Code != http.StatusOK {
				t.Fatalf("submit-review %s falhou: %d %s", item.t, r.Code, r.Body.String())
			}
			if r := doJSON(t, router, http.MethodPost, "/api/v1/content/"+item.t+"/"+item.id.String()+"/validate", adminTok, map[string]any{
				"approved": true, "validated_by": "Especialista Libras Homolog",
			}); r.Code != http.StatusOK {
				t.Fatalf("validate %s falhou: %d %s", item.t, r.Code, r.Body.String())
			}
			if r := doJSON(t, router, http.MethodPost, "/api/v1/content/"+item.t+"/"+item.id.String()+"/publish", instATok, nil); r.Code != http.StatusOK {
				t.Fatalf("publish %s falhou: %d %s", item.t, r.Code, r.Body.String())
			}
		}
	})

	// =========================================================================
	// JORNADA 1 — NOVO ESTUDANTE (Catálogo, matrícula, lição parcial, retomada, conclusão, progresso, revisão)
	// =========================================================================
	t.Run("Jornada_1_Novo_Estudante", func(t *testing.T) {
		// Conhece cursos disponíveis (público)
		rCatalog := doJSON(t, router, http.MethodGet, "/api/v1/courses?language_code=libras", "", nil)
		if rCatalog.Code != http.StatusOK || !strings.Contains(rCatalog.Body.String(), courseSlug) {
			t.Fatalf("catálogo público não exibiu curso publicado: %d %s", rCatalog.Code, rCatalog.Body.String())
		}

		// Matricula-se
		if r := doJSON(t, router, http.MethodPost, "/api/v1/courses/"+courseID.String()+"/enroll", stud1Tok, nil); r.Code != http.StatusCreated {
			t.Fatalf("matrícula falhou: %d", r.Code)
		}

		// Carrega exercícios da Lição 1
		rExList := doJSON(t, router, http.MethodGet, "/api/v1/lessons/"+l1ID.String()+"/exercises", stud1Tok, nil)
		if rExList.Code != http.StatusOK {
			t.Fatalf("listar exercícios falhou: %d", rExList.Code)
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
		_ = json.Unmarshal(rExList.Body.Bytes(), &exList)
		if len(exList.Items) != 2 {
			t.Fatalf("esperava 2 exercícios, obteve %d", len(exList.Items))
		}

		// Resolve EX1 errado primeiro (para gerar feedback explicativo e agendar dificuldade no SRS), depois acerta EX1
		wrongOpt := exList.Items[0].Options[1].ID
		correctOpt := exList.Items[0].Options[0].ID

		rWrong := doJSON(t, router, http.MethodPost, "/api/v1/lessons/"+l1ID.String()+"/exercises/"+ex1ID.String()+"/attempts", stud1Tok, map[string]any{
			"selected_option_id": wrongOpt,
		})
		if rWrong.Code != http.StatusCreated || !strings.Contains(rWrong.Body.String(), "outra configuração") {
			t.Fatalf("feedback de erro inesperado: %d %s", rWrong.Code, rWrong.Body.String())
		}

		rRight := doJSON(t, router, http.MethodPost, "/api/v1/lessons/"+l1ID.String()+"/exercises/"+ex1ID.String()+"/attempts", stud1Tok, map[string]any{
			"selected_option_id": correctOpt,
		})
		if rRight.Code != http.StatusCreated || !strings.Contains(rRight.Body.String(), `"is_correct":true`) {
			t.Fatalf("acerto EX1 falhou: %d %s", rRight.Code, rRight.Body.String())
		}

		// Estudante SAI no meio da lição e RETORNA depois: EX1 deve vir com already_answered_correctly=true e EX2=false
		rResume := doJSON(t, router, http.MethodGet, "/api/v1/lessons/"+l1ID.String()+"/exercises", stud1Tok, nil)
		var resumed struct {
			Items []struct {
				ID                       uuid.UUID `json:"id"`
				AlreadyAnsweredCorrectly bool      `json:"already_answered_correctly"`
			} `json:"items"`
		}
		_ = json.Unmarshal(rResume.Body.Bytes(), &resumed)
		if !resumed.Items[0].AlreadyAnsweredCorrectly || resumed.Items[1].AlreadyAnsweredCorrectly {
			t.Fatalf("retomada de lição não preservou ponto exato: %+v", resumed.Items)
		}

		// Resolve EX2 (ordenação sintática) e conclui Lição 1 (e Unidade 1)
		rOrder := doJSON(t, router, http.MethodPost, "/api/v1/lessons/"+l1ID.String()+"/exercises/"+ex2ID.String()+"/attempts", stud1Tok, map[string]any{
			"ordered_tokens": []string{"SEU", "NOME", "QUAL?"},
		})
		if rOrder.Code != http.StatusCreated || !strings.Contains(rOrder.Body.String(), `"is_correct":true`) {
			t.Fatalf("acerto EX2 falhou: %d %s", rOrder.Code, rOrder.Body.String())
		}

		rComplete := doJSON(t, router, http.MethodPost, "/api/v1/lessons/"+l1ID.String()+"/complete", stud1Tok, nil)
		if rComplete.Code != http.StatusOK || !strings.Contains(rComplete.Body.String(), `"passed":true`) {
			t.Fatalf("conclusão da lição falhou: %d %s", rComplete.Code, rComplete.Body.String())
		}

		// Consulta progresso: Unidade 1 deve constar como mastered
		rProg := doJSON(t, router, http.MethodGet, "/api/v1/progress", stud1Tok, nil)
		if rProg.Code != http.StatusOK || !strings.Contains(rProg.Body.String(), `"status":"mastered"`) {
			t.Fatalf("progresso não refletiu unidade concluída: %d %s", rProg.Code, rProg.Body.String())
		}

		// Realiza revisão pendente
		rDue := doJSON(t, router, http.MethodGet, "/api/v1/reviews/due", stud1Tok, nil)
		if rDue.Code != http.StatusOK || !strings.Contains(rDue.Body.String(), dictID.String()) {
			t.Fatalf("revisão pendente não listou sinal com erro prévio: %d %s", rDue.Code, rDue.Body.String())
		}
		rRevSub := doJSON(t, router, http.MethodPost, "/api/v1/reviews/"+dictID.String()+"/submit", stud1Tok, map[string]any{
			"is_correct": true,
		})
		if rRevSub.Code != http.StatusOK || !strings.Contains(rRevSub.Body.String(), `"mastery_level":"reviewing"`) {
			t.Fatalf("submissão de revisão falhou: %d %s", rRevSub.Code, rRevSub.Body.String())
		}
	})

	// =========================================================================
	// JORNADA 2 — ESTUDANTE RECORRENTE (Retornar, pendentes, repetir com dificuldade, avançar)
	// =========================================================================
	t.Run("Jornada_2_Estudante_Recorrente", func(t *testing.T) {
		// Verifica trilha: Lição 1 completed e Lição 2 available
		rUnits := doJSON(t, router, http.MethodGet, "/api/v1/courses/"+courseID.String()+"/units", stud1Tok, nil)
		if rUnits.Code != http.StatusOK || !strings.Contains(rUnits.Body.String(), `"status":"completed"`) || !strings.Contains(rUnits.Body.String(), `"status":"available"`) {
			t.Fatalf("trilha de retorno inesperada: %d %s", rUnits.Code, rUnits.Body.String())
		}

		// Pode repetir a Lição 1 (conteúdo já concluído)
		if r := doJSON(t, router, http.MethodGet, "/api/v1/lessons/"+l1ID.String(), stud1Tok, nil); r.Code != http.StatusOK {
			t.Fatalf("repetir lição concluída falhou: %d", r.Code)
		}

		// Avança para Lição 2 da Unidade 2 e conclui
		if r := doJSON(t, router, http.MethodGet, "/api/v1/lessons/"+l2ID.String(), stud1Tok, nil); r.Code != http.StatusOK {
			t.Fatalf("acessar Lição 2 desbloqueada falhou: %d", r.Code)
		}
		if r := doJSON(t, router, http.MethodPost, "/api/v1/lessons/"+l2ID.String()+"/complete", stud1Tok, nil); r.Code != http.StatusOK {
			t.Fatalf("concluir Lição 2 falhou: %d", r.Code)
		}

		// Verifica evolução atualizada (2 lições concluídas)
		rProg := doJSON(t, router, http.MethodGet, "/api/v1/progress", stud1Tok, nil)
		if rProg.Code != http.StatusOK || !strings.Contains(rProg.Body.String(), `"completed_lessons":2`) {
			t.Fatalf("evolução após avançar no curso inesperada: %d %s", rProg.Code, rProg.Body.String())
		}
	})

	// =========================================================================
	// JORNADA 4 — SEGURANÇA (Acesso cruzado, edição de terceiro, manipulação, sessão expirada)
	// =========================================================================
	t.Run("Jornada_4_Seguranca_E_Integridade", func(t *testing.T) {
		// 1. Estudante 2 não enxerga progresso do Estudante 1 (completed_lessons = 0)
		rStud2Prog := doJSON(t, router, http.MethodGet, "/api/v1/progress", stud2Tok, nil)
		if rStud2Prog.Code != http.StatusOK || !strings.Contains(rStud2Prog.Body.String(), `"completed_lessons":0`) {
			t.Fatalf("isolamento entre estudantes falhou: %s", rStud2Prog.Body.String())
		}

		// 2. Instrutor B não edita curso de Instrutor A (403)
		if r := doJSON(t, router, http.MethodPut, "/api/v1/content/courses/"+courseID.String(), instBTok, map[string]any{
			"slug": courseSlug, "title": "Alteração Indevida", "description": "X", "language_code": "libras", "level": "A1",
		}); r.Code != http.StatusForbidden {
			t.Fatalf("esperava 403 para edição cruzada de instrutor, obteve %d", r.Code)
		}

		// 3. Estudante não pode publicar nem validar (403)
		if r := doJSON(t, router, http.MethodPost, "/api/v1/content/course/"+courseID.String()+"/publish", stud1Tok, nil); r.Code != http.StatusForbidden {
			t.Fatalf("esperava 403 para estudante publicando conteúdo, obteve %d", r.Code)
		}
		if r := doJSON(t, router, http.MethodPost, "/api/v1/content/course/"+courseID.String()+"/validate", instATok, map[string]any{"approved": true}); r.Code != http.StatusForbidden {
			t.Fatalf("esperava 403 para instrutor validando próprio conteúdo, obteve %d", r.Code)
		}

		// 4. Resposta inválida / tentativa de manipular is_correct pelo cliente
		if r := doJSON(t, router, http.MethodPost, "/api/v1/lessons/"+l1ID.String()+"/exercises/"+ex1ID.String()+"/attempts", stud1Tok, map[string]any{
			"selected_option_id": uuid.New(),
		}); r.Code != http.StatusNotFound {
			t.Fatalf("esperava 404 para opção inexistente, obteve %d", r.Code)
		}
		if r := doJSON(t, router, http.MethodPost, "/api/v1/lessons/"+l1ID.String()+"/exercises/"+ex1ID.String()+"/attempts", stud1Tok, map[string]any{
			"selected_option_id": uuid.New(),
			"is_correct":         true,
		}); r.Code != http.StatusBadRequest {
			t.Fatalf("esperava 400 ao tentar injetar is_correct no JSON, obteve %d", r.Code)
		}

		// 5. Estudante 2 não matriculado tentando abrir Lição 2 bloqueada (403)
		if r := doJSON(t, router, http.MethodGet, "/api/v1/lessons/"+l2ID.String(), stud2Tok, nil); r.Code != http.StatusForbidden {
			t.Fatalf("esperava 403 para lição bloqueada, obteve %d", r.Code)
		}

		// 6. Sessão inválida e expirada (401)
		expiredTok := makeExpiredJWT(t, jwtSecret, stud1Sub, "stud1@sinaliza.edu")
		if r := doJSON(t, router, http.MethodGet, "/api/v1/me", expiredTok, nil); r.Code != http.StatusUnauthorized {
			t.Fatalf("esperava 401 para token expirado, obteve %d", r.Code)
		}
		if r := doJSON(t, router, http.MethodGet, "/api/v1/me", "token-invalido", nil); r.Code != http.StatusUnauthorized {
			t.Fatalf("esperava 401 para token malformado, obteve %d", r.Code)
		}
	})
}
