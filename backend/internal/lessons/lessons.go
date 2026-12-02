package lessons

import (
	"context"
	"errors"
	"net/http"

	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/auth"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/database"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/middleware"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/response"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var ErrLessonLocked = errors.New("lição bloqueada: conclua as lições anteriores para liberar")

type LessonDetail struct {
	ID                uuid.UUID `json:"id"`
	UnitID            uuid.UUID `json:"unit_id"`
	CourseID          uuid.UUID `json:"course_id"`
	Title             string    `json:"title"`
	Description       string    `json:"description"`
	Introduction      string    `json:"introduction"`
	Explanation       string    `json:"explanation"`
	LessonType        string    `json:"lesson_type"`
	DisplayOrder      int       `json:"display_order"`
	EstimatedMinutes  int       `json:"estimated_minutes"`
	MinMasteryPercent int       `json:"min_mastery_percent"`
	Status            string    `json:"status"`
	BestScorePercent  int       `json:"best_score_percent"`
	ExerciseCount     int       `json:"exercise_count"`
}

type Service struct {
	db *database.DB
}

func NewService(db *database.DB) *Service {
	return &Service{db: db}
}

func (s *Service) GetLesson(ctx context.Context, user auth.User, lessonID uuid.UUID) (LessonDetail, error) {
	var out LessonDetail
	err := s.db.Pool.QueryRow(ctx, `
		SELECT
			l.id, l.unit_id, u.course_id, l.title, l.description, l.introduction, l.explanation,
			l.lesson_type, l.display_order, l.estimated_minutes, l.min_mastery_percent,
			COALESCE(ulp.status, 'locked') AS status,
			COALESCE(ulp.best_score_percent, 0) AS best_score_percent,
			(SELECT COUNT(*) FROM exercises e WHERE e.lesson_id = l.id) AS exercise_count
		FROM lessons l
		JOIN units u ON u.id = l.unit_id
		JOIN courses c ON c.id = u.course_id
		LEFT JOIN user_lesson_progress ulp ON ulp.lesson_id = l.id AND ulp.user_id = $2
		WHERE l.id = $1
		  AND l.content_status = 'publicado'
		  AND u.content_status = 'publicado'
		  AND c.content_status = 'publicado'
	`, lessonID, user.ID).Scan(
		&out.ID, &out.UnitID, &out.CourseID, &out.Title, &out.Description, &out.Introduction, &out.Explanation,
		&out.LessonType, &out.DisplayOrder, &out.EstimatedMinutes, &out.MinMasteryPercent,
		&out.Status, &out.BestScorePercent, &out.ExerciseCount,
	)
	if err != nil {
		return LessonDetail{}, err
	}

	if user.Role == auth.RoleStudent && out.Status == "locked" {
		return LessonDetail{}, ErrLessonLocked
	}
	return out, nil
}

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetLesson(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	lessonID, err := uuid.Parse(chi.URLParam(r, "lessonId"))
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "ID inválido", "lessonId deve ser um UUID válido.")
		return
	}

	lesson, err := h.svc.GetLesson(r.Context(), u, lessonID)
	if errors.Is(err, pgx.ErrNoRows) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusNotFound, "https://sinaliza.edu/errors/not-found", "Lição não encontrada", "A lição solicitada não existe ou não está publicada.")
		return
	}
	if errors.Is(err, ErrLessonLocked) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusForbidden, "https://sinaliza.edu/errors/lesson-locked", "Lição bloqueada", err.Error())
		return
	}
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro ao consultar lição", "Não foi possível carregar os dados da lição.")
		return
	}

	response.JSON(w, http.StatusOK, lesson)
}
