package reviews

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/auth"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/database"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/middleware"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/response"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type DueReviewItem struct {
	DictionaryEntryID uuid.UUID  `json:"dictionary_entry_id"`
	CourseID          uuid.UUID  `json:"course_id"`
	TermPT            string     `json:"term_pt"`
	Category          string     `json:"category"`
	Gloss             *string    `json:"gloss,omitempty"`
	EaseFactor        float64    `json:"ease_factor"`
	MasteryLevel      string     `json:"mastery_level"`
	IntervalDays      int        `json:"interval_days"`
	Repetitions       int        `json:"repetitions"`
	NextReviewAt      time.Time  `json:"next_review_at"`
	LastReviewedAt    *time.Time `json:"last_reviewed_at,omitempty"`
}

type SubmitInput struct {
	IsCorrect      bool `json:"is_correct"`
	ResponseTimeMs *int `json:"response_time_ms"`
}

type SubmitResult struct {
	DictionaryEntryID uuid.UUID `json:"dictionary_entry_id"`
	EaseFactor        float64   `json:"ease_factor"`
	IntervalDays      int       `json:"interval_days"`
	Repetitions       int       `json:"repetitions"`
	MasteryLevel      string    `json:"mastery_level"`
	NextReviewAt      time.Time `json:"next_review_at"`
}

type Service struct {
	db *database.DB
}

func NewService(db *database.DB) *Service {
	return &Service{db: db}
}

func (s *Service) ListDue(ctx context.Context, userID uuid.UUID, p response.PaginationParams) ([]DueReviewItem, int, error) {
	var total int
	err := s.db.Pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM user_review_items uri
		JOIN dictionary_entries d ON d.id = uri.dictionary_entry_id
		WHERE uri.user_id = $1 AND uri.next_review_at <= NOW() AND d.content_status = 'publicado'
	`, userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := s.db.Pool.Query(ctx, `
		SELECT
			uri.dictionary_entry_id, d.course_id, d.term_pt, d.category, lsm.gloss,
			uri.ease_factor, uri.mastery_level, uri.interval_days, uri.repetitions, uri.next_review_at, uri.last_reviewed_at
		FROM user_review_items uri
		JOIN dictionary_entries d ON d.id = uri.dictionary_entry_id
		LEFT JOIN libras_sign_metadata lsm ON lsm.dictionary_entry_id = d.id
		WHERE uri.user_id = $1 AND uri.next_review_at <= NOW() AND d.content_status = 'publicado'
		ORDER BY uri.ease_factor ASC, uri.next_review_at ASC
		LIMIT $2 OFFSET $3
	`, userID, p.PageSize, p.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []DueReviewItem
	for rows.Next() {
		var item DueReviewItem
		if err := rows.Scan(
			&item.DictionaryEntryID, &item.CourseID, &item.TermPT, &item.Category, &item.Gloss,
			&item.EaseFactor, &item.MasteryLevel, &item.IntervalDays, &item.Repetitions, &item.NextReviewAt, &item.LastReviewedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (s *Service) SubmitReview(ctx context.Context, userID, entryID uuid.UUID, isCorrect bool) (SubmitResult, error) {
	var out SubmitResult
	out.DictionaryEntryID = entryID

	err := s.db.WithTx(ctx, func(txCtx context.Context, tx pgx.Tx) error {
		var cur SM2State
		err := tx.QueryRow(txCtx, `
			SELECT ease_factor, interval_days, repetitions, mastery_level, next_review_at
			FROM user_review_items
			WHERE user_id = $1 AND dictionary_entry_id = $2
			FOR UPDATE
		`, userID, entryID).Scan(&cur.EaseFactor, &cur.IntervalDays, &cur.Repetitions, &cur.MasteryLevel, &cur.NextReviewAt)
		if err != nil {
			return err
		}

		now := time.Now().UTC()
		next := NextSM2(cur, isCorrect, now)

		_, err = tx.Exec(txCtx, `
			UPDATE user_review_items
			SET ease_factor = $3, interval_days = $4, repetitions = $5, mastery_level = $6, next_review_at = $7, last_reviewed_at = $8
			WHERE user_id = $1 AND dictionary_entry_id = $2
		`, userID, entryID, next.EaseFactor, next.IntervalDays, next.Repetitions, next.MasteryLevel, next.NextReviewAt, now)
		if err != nil {
			return err
		}

		_, err = tx.Exec(txCtx, `
			INSERT INTO user_study_days (user_id, study_date, reviews_completed)
			VALUES ($1, CURRENT_DATE, 1)
			ON CONFLICT (user_id, study_date) DO UPDATE
			SET reviews_completed = user_study_days.reviews_completed + 1
		`, userID)
		if err != nil {
			return err
		}

		out.EaseFactor = next.EaseFactor
		out.IntervalDays = next.IntervalDays
		out.Repetitions = next.Repetitions
		out.MasteryLevel = next.MasteryLevel
		out.NextReviewAt = next.NextReviewAt
		return nil
	})
	return out, err
}

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) ListDue(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	p := response.ParsePagination(r)
	items, total, err := h.svc.ListDue(r.Context(), u.ID, p)
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro ao consultar revisões", "Não foi possível carregar os itens pendentes de revisão.")
		return
	}
	response.JSON(w, http.StatusOK, response.NewPaginated(items, p, total))
}

func (h *Handler) SubmitReview(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	entryID, err := uuid.Parse(chi.URLParam(r, "entryId"))
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "ID inválido", "entryId deve ser um UUID válido.")
		return
	}

	var in SubmitInput
	if err := response.DecodeJSON(w, r, &in, response.DefaultMaxBodyBytes); err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "Payload inválido", err.Error())
		return
	}

	res, err := h.svc.SubmitReview(r.Context(), u.ID, entryID, in.IsCorrect)
	if errors.Is(err, pgx.ErrNoRows) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusNotFound, "https://sinaliza.edu/errors/not-found", "Item de revisão não encontrado", "Este sinal ainda não faz parte da sua fila de revisão.")
		return
	}
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro ao registrar revisão", "Não foi possível atualizar o agendamento de revisão.")
		return
	}
	response.JSON(w, http.StatusOK, res)
}
