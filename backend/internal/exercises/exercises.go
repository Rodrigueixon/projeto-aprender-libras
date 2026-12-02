package exercises

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"

	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/auth"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/database"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/middleware"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/response"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/lessons"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// PublicOption representa uma alternativa entregue ao estudante (sem is_correct para evitar vazamento).
type PublicOption struct {
	ID           uuid.UUID `json:"id"`
	OptionText   *string   `json:"option_text,omitempty"`
	MediaURL     *string   `json:"media_url,omitempty"`
	MediaType    *string   `json:"media_type,omitempty"`
	DisplayOrder int       `json:"display_order"`
}

// PublicExercise representa um exercício entregue ao player sem entregar a resposta.
type PublicExercise struct {
	ID                     uuid.UUID       `json:"id"`
	LessonID               uuid.UUID       `json:"lesson_id"`
	DictionaryEntryID      *uuid.UUID      `json:"dictionary_entry_id,omitempty"`
	ExerciseType           string          `json:"exercise_type"`
	Prompt                 string          `json:"prompt"`
	ShowGlossHint          bool            `json:"show_gloss_hint"`
	SignGloss              *string         `json:"sign_gloss,omitempty"`
	MediaURL               *string         `json:"media_url,omitempty"`
	MediaType              *string         `json:"media_type,omitempty"`
	DisplayOrder           int             `json:"display_order"`
	AlreadyAnsweredCorrect bool            `json:"already_answered_correctly"`
	Config                 json.RawMessage `json:"config"`
	Options                []PublicOption  `json:"options"`
}

type AttemptInput struct {
	SelectedOptionID *uuid.UUID `json:"selected_option_id"`
	OrderedTokens    []string   `json:"ordered_tokens"`
	ResponseTimeMs   *int       `json:"response_time_ms"`
}

type AttemptResult struct {
	AttemptID           uuid.UUID  `json:"attempt_id"`
	ExerciseID          uuid.UUID  `json:"exercise_id"`
	IsCorrect           bool       `json:"is_correct"`
	CorrectOptionID     *uuid.UUID `json:"correct_option_id,omitempty"`
	AcceptedOrder       []string   `json:"accepted_order,omitempty"`
	FeedbackExplanation string     `json:"feedback_explanation"`
	SignGloss           *string    `json:"sign_gloss,omitempty"`
}

type Service struct {
	db *database.DB
}

func NewService(db *database.DB) *Service {
	return &Service{db: db}
}

func (s *Service) ListForLesson(ctx context.Context, user auth.User, lessonID uuid.UUID) ([]PublicExercise, error) {
	var status string
	err := s.db.Pool.QueryRow(ctx, `
		SELECT COALESCE(ulp.status, 'locked')
		FROM lessons l
		JOIN units u ON u.id = l.unit_id
		JOIN courses c ON c.id = u.course_id
		LEFT JOIN user_lesson_progress ulp ON ulp.lesson_id = l.id AND ulp.user_id = $2
		WHERE l.id = $1
		  AND l.content_status = 'publicado'
		  AND u.content_status = 'publicado'
		  AND c.content_status = 'publicado'
	`, lessonID, user.ID).Scan(&status)
	if err != nil {
		return nil, err
	}
	if user.Role == auth.RoleStudent && status == "locked" {
		return nil, lessons.ErrLessonLocked
	}

	rows, err := s.db.Pool.Query(ctx, `
		SELECT
			e.id, e.lesson_id, e.dictionary_entry_id, e.exercise_type, e.prompt,
			e.show_gloss_hint,
			CASE WHEN e.show_gloss_hint THEN lsm.gloss ELSE NULL END AS sign_gloss,
			ma.public_url, ma.media_type, e.display_order,
			COALESCE((
				SELECT uea.is_correct
				FROM user_exercise_attempts uea
				WHERE uea.user_id = $2 AND uea.exercise_id = e.id
				ORDER BY uea.created_at DESC
				LIMIT 1
			), false) AS already_answered_correctly,
			e.config_json
		FROM exercises e
		LEFT JOIN libras_sign_metadata lsm ON lsm.dictionary_entry_id = e.dictionary_entry_id
		LEFT JOIN media_assets ma ON ma.id = e.media_asset_id
		WHERE e.lesson_id = $1
		ORDER BY e.display_order ASC
	`, lessonID, user.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []PublicExercise{}
	idxByID := make(map[uuid.UUID]int)
	for rows.Next() {
		var ex PublicExercise
		if err := rows.Scan(
			&ex.ID, &ex.LessonID, &ex.DictionaryEntryID, &ex.ExerciseType, &ex.Prompt,
			&ex.ShowGlossHint, &ex.SignGloss, &ex.MediaURL, &ex.MediaType, &ex.DisplayOrder,
			&ex.AlreadyAnsweredCorrect, &ex.Config,
		); err != nil {
			return nil, err
		}
		// Remove accepted_orders de config_json antes de enviar ao cliente.
		ex.Config = sanitizeConfigForClient(ex.Config)
		ex.Options = []PublicOption{}
		idxByID[ex.ID] = len(items)
		items = append(items, ex)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(items) == 0 {
		return items, nil
	}

	optRows, err := s.db.Pool.Query(ctx, `
		SELECT eo.id, eo.exercise_id, eo.option_text, ma.public_url, ma.media_type, eo.display_order
		FROM exercise_options eo
		JOIN exercises e ON e.id = eo.exercise_id
		LEFT JOIN media_assets ma ON ma.id = eo.media_asset_id
		WHERE e.lesson_id = $1
		ORDER BY e.display_order ASC, eo.display_order ASC
	`, lessonID)
	if err != nil {
		return nil, err
	}
	defer optRows.Close()

	for optRows.Next() {
		var exID uuid.UUID
		var opt PublicOption
		if err := optRows.Scan(&opt.ID, &exID, &opt.OptionText, &opt.MediaURL, &opt.MediaType, &opt.DisplayOrder); err != nil {
			return nil, err
		}
		if idx, ok := idxByID[exID]; ok {
			items[idx].Options = append(items[idx].Options, opt)
		}
	}
	return items, optRows.Err()
}

func (s *Service) SubmitAttempt(ctx context.Context, user auth.User, lessonID, exerciseID uuid.UUID, in AttemptInput) (AttemptResult, error) {
	var exerciseType string
	var configRaw []byte
	var signGloss *string
	var dictEntryID *uuid.UUID

	err := s.db.Pool.QueryRow(ctx, `
		SELECT e.exercise_type, e.config_json, lsm.gloss, e.dictionary_entry_id
		FROM exercises e
		JOIN lessons l ON l.id = e.lesson_id
		LEFT JOIN libras_sign_metadata lsm ON lsm.dictionary_entry_id = e.dictionary_entry_id
		WHERE e.id = $1 AND e.lesson_id = $2 AND l.content_status = 'publicado'
	`, exerciseID, lessonID).Scan(&exerciseType, &configRaw, &signGloss, &dictEntryID)
	if err != nil {
		return AttemptResult{}, err
	}

	var isCorrect bool
	var correctOptionID *uuid.UUID
	var acceptedOrder []string
	var feedback string
	var tokensJSON []byte

	if exerciseType == "structure_ordering" {
		var cfg struct {
			AcceptedOrders    [][]string `json:"accepted_orders"`
			FeedbackCorrect   string     `json:"feedback_correct"`
			FeedbackIncorrect string     `json:"feedback_incorrect"`
		}
		_ = json.Unmarshal(configRaw, &cfg)
		if len(cfg.AcceptedOrders) > 0 {
			acceptedOrder = cfg.AcceptedOrders[0]
			for _, candidate := range cfg.AcceptedOrders {
				if reflect.DeepEqual(candidate, in.OrderedTokens) {
					isCorrect = true
					break
				}
			}
		}
		if isCorrect {
			feedback = cfg.FeedbackCorrect
		} else {
			feedback = cfg.FeedbackIncorrect
		}
		if feedback == "" {
			if isCorrect {
				feedback = "Estrutura sintática em Libras correta."
			} else {
				feedback = "Revise a ordenação dos elementos respeitando a estrutura da Libras."
			}
		}
		tokensJSON, _ = json.Marshal(in.OrderedTokens)
	} else {
		if in.SelectedOptionID == nil {
			return AttemptResult{}, errors.New("selected_option_id é obrigatório para este exercício")
		}

		err := s.db.Pool.QueryRow(ctx, `
			SELECT is_correct, feedback_explanation
			FROM exercise_options
			WHERE id = $1 AND exercise_id = $2
		`, *in.SelectedOptionID, exerciseID).Scan(&isCorrect, &feedback)
		if err != nil {
			return AttemptResult{}, err
		}

		var cid uuid.UUID
		if err := s.db.Pool.QueryRow(ctx, `
			SELECT id FROM exercise_options WHERE exercise_id = $1 AND is_correct = true LIMIT 1
		`, exerciseID).Scan(&cid); err == nil {
			correctOptionID = &cid
		}
	}

	var attemptID uuid.UUID
	err = s.db.WithTx(ctx, func(txCtx context.Context, tx pgx.Tx) error {
		if err := tx.QueryRow(txCtx, `
			INSERT INTO user_exercise_attempts (user_id, lesson_id, exercise_id, selected_option_id, submitted_tokens, is_correct, response_time_ms)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id
		`, user.ID, lessonID, exerciseID, in.SelectedOptionID, nullableJSON(tokensJSON), isCorrect, in.ResponseTimeMs).Scan(&attemptID); err != nil {
			return err
		}

		_, err := tx.Exec(txCtx, `
			INSERT INTO user_lesson_progress (user_id, lesson_id, status, attempts_count)
			VALUES ($1, $2, 'in_progress', 1)
			ON CONFLICT (user_id, lesson_id) DO UPDATE
			SET
				status = CASE WHEN user_lesson_progress.status = 'completed' THEN 'completed' ELSE 'in_progress' END,
				attempts_count = user_lesson_progress.attempts_count + 1,
				updated_at = NOW()
		`, user.ID, lessonID)
		if err != nil {
			return err
		}

		// Se o estudante demonstrou dificuldade (erro), agenda o sinal imediatamente para revisão espaçada.
		if !isCorrect && dictEntryID != nil {
			_, err = tx.Exec(txCtx, `
				INSERT INTO user_review_items (user_id, dictionary_entry_id, ease_factor, interval_days, repetitions, mastery_level, next_review_at)
				VALUES ($1, $2, 2.30, 1, 0, 'learning', NOW())
				ON CONFLICT (user_id, dictionary_entry_id) DO UPDATE
				SET
					ease_factor = GREATEST(1.30, user_review_items.ease_factor - 0.15),
					interval_days = 1,
					repetitions = 0,
					mastery_level = 'learning',
					next_review_at = NOW()
			`, user.ID, *dictEntryID)
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return AttemptResult{}, err
	}

	return AttemptResult{
		AttemptID:           attemptID,
		ExerciseID:          exerciseID,
		IsCorrect:           isCorrect,
		CorrectOptionID:     correctOptionID,
		AcceptedOrder:       acceptedOrder,
		FeedbackExplanation: feedback,
		SignGloss:           signGloss,
	}, nil
}

func sanitizeConfigForClient(raw []byte) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage(`{}`)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return json.RawMessage(`{}`)
	}
	delete(m, "accepted_orders")
	delete(m, "feedback_correct")
	delete(m, "feedback_incorrect")
	out, err := json.Marshal(m)
	if err != nil {
		return json.RawMessage(`{}`)
	}
	return out
}

func nullableJSON(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	return b
}

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) ListLessonExercises(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	lessonID, err := uuid.Parse(chi.URLParam(r, "lessonId"))
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "ID inválido", "lessonId deve ser um UUID válido.")
		return
	}

	items, err := h.svc.ListForLesson(r.Context(), u, lessonID)
	if errors.Is(err, pgx.ErrNoRows) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusNotFound, "https://sinaliza.edu/errors/not-found", "Lição não encontrada", "A lição solicitada não existe ou não está publicada.")
		return
	}
	if errors.Is(err, lessons.ErrLessonLocked) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusForbidden, "https://sinaliza.edu/errors/lesson-locked", "Lição bloqueada", err.Error())
		return
	}
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro ao carregar exercícios", "Não foi possível obter os exercícios da lição.")
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) SubmitAttempt(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	lessonID, err := uuid.Parse(chi.URLParam(r, "lessonId"))
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "ID inválido", "lessonId deve ser um UUID válido.")
		return
	}
	exerciseID, err := uuid.Parse(chi.URLParam(r, "exerciseId"))
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "ID inválido", "exerciseId deve ser um UUID válido.")
		return
	}

	var in AttemptInput
	if err := response.DecodeJSON(w, r, &in, response.DefaultMaxBodyBytes); err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "Payload inválido", err.Error())
		return
	}

	res, err := h.svc.SubmitAttempt(r.Context(), u, lessonID, exerciseID, in)
	if errors.Is(err, pgx.ErrNoRows) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusNotFound, "https://sinaliza.edu/errors/not-found", "Exercício ou alternativa não encontrada", "Verifique os identificadores informados.")
		return
	}
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusUnprocessableEntity, "https://sinaliza.edu/errors/validation", "Tentativa inválida", err.Error())
		return
	}

	response.JSON(w, http.StatusCreated, res)
}
