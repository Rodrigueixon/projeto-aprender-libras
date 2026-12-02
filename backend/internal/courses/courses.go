package courses

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/auth"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/database"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/middleware"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/response"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Course struct {
	ID              uuid.UUID `json:"id"`
	Slug            string    `json:"slug"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	LanguageCode    string    `json:"language_code"`
	Level           string    `json:"level"`
	Modality        string    `json:"modality"`
	Prerequisites   string    `json:"prerequisites"`
	Objectives      string    `json:"objectives"`
	Competencies    string    `json:"competencies"`
	DisplayOrder    int       `json:"display_order"`
	ContentStatus   string    `json:"content_status"`
	IsEnrolled      bool      `json:"is_enrolled"`
	ProgressPercent int       `json:"progress_percent"`
}

type LessonSummary struct {
	ID                uuid.UUID `json:"id"`
	Title             string    `json:"title"`
	Description       string    `json:"description"`
	LessonType        string    `json:"lesson_type"`
	DisplayOrder      int       `json:"display_order"`
	EstimatedMinutes  int       `json:"estimated_minutes"`
	MinMasteryPercent int       `json:"min_mastery_percent"`
	Status            string    `json:"status"`
	BestScorePercent  int       `json:"best_score_percent"`
}

type UnitWithLessons struct {
	ID                  uuid.UUID       `json:"id"`
	CourseID            uuid.UUID       `json:"course_id"`
	Title               string          `json:"title"`
	Description         string          `json:"description"`
	LearningObjectives  string          `json:"learning_objectives"`
	ApplicationContexts string          `json:"application_contexts"`
	DisplayOrder        int             `json:"display_order"`
	MinMasteryPercent   int             `json:"min_mastery_percent"`
	Lessons             []LessonSummary `json:"lessons"`
}

type Service struct {
	db *database.DB
}

func NewService(db *database.DB) *Service {
	return &Service{db: db}
}

func (s *Service) ListPublished(ctx context.Context, userID *uuid.UUID, lang, level string, p response.PaginationParams) ([]Course, int, error) {
	lang = strings.TrimSpace(lang)
	level = strings.TrimSpace(level)

	var total int
	err := s.db.Pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM courses
		WHERE content_status = 'publicado'
		  AND ($1 = '' OR language_code = $1)
		  AND ($2 = '' OR level = $2)
	`, lang, level).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := s.db.Pool.Query(ctx, `
		SELECT
			c.id, c.slug, c.title, c.description, c.language_code, c.level, c.modality,
			c.prerequisites, c.objectives, c.competencies, c.display_order, c.content_status,
			CASE WHEN $3::uuid IS NOT NULL AND EXISTS (
				SELECT 1 FROM course_enrollments ce WHERE ce.course_id = c.id AND ce.user_id = $3
			) THEN true ELSE false END AS is_enrolled,
			CASE WHEN $3::uuid IS NOT NULL THEN COALESCE((
				SELECT ROUND(
					100.0 * COUNT(*) FILTER (WHERE ulp.status = 'completed') / NULLIF(COUNT(l.id), 0)
				)::int
				FROM units u
				JOIN lessons l ON l.unit_id = u.id AND l.content_status = 'publicado'
				LEFT JOIN user_lesson_progress ulp ON ulp.lesson_id = l.id AND ulp.user_id = $3
				WHERE u.course_id = c.id AND u.content_status = 'publicado'
			), 0) ELSE 0 END AS progress_percent
		FROM courses c
		WHERE c.content_status = 'publicado'
		  AND ($1 = '' OR c.language_code = $1)
		  AND ($2 = '' OR c.level = $2)
		ORDER BY c.display_order ASC, c.created_at ASC
		LIMIT $4 OFFSET $5
	`, lang, level, userID, p.PageSize, p.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []Course
	for rows.Next() {
		var c Course
		if err := rows.Scan(
			&c.ID, &c.Slug, &c.Title, &c.Description, &c.LanguageCode, &c.Level, &c.Modality,
			&c.Prerequisites, &c.Objectives, &c.Competencies, &c.DisplayOrder, &c.ContentStatus,
			&c.IsEnrolled, &c.ProgressPercent,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, c)
	}
	return items, total, rows.Err()
}

func (s *Service) GetCourse(ctx context.Context, slugOrID string, userID *uuid.UUID) (Course, error) {
	var c Course
	var query string
	var arg any

	if parsedID, err := uuid.Parse(slugOrID); err == nil {
		arg = parsedID
		query = `
			SELECT
				c.id, c.slug, c.title, c.description, c.language_code, c.level, c.modality,
				c.prerequisites, c.objectives, c.competencies, c.display_order, c.content_status,
				CASE WHEN $2::uuid IS NOT NULL AND EXISTS (
					SELECT 1 FROM course_enrollments ce WHERE ce.course_id = c.id AND ce.user_id = $2
				) THEN true ELSE false END,
				0
			FROM courses c
			WHERE c.id = $1 AND c.content_status = 'publicado'
		`
	} else {
		arg = slugOrID
		query = `
			SELECT
				c.id, c.slug, c.title, c.description, c.language_code, c.level, c.modality,
				c.prerequisites, c.objectives, c.competencies, c.display_order, c.content_status,
				CASE WHEN $2::uuid IS NOT NULL AND EXISTS (
					SELECT 1 FROM course_enrollments ce WHERE ce.course_id = c.id AND ce.user_id = $2
				) THEN true ELSE false END,
				0
			FROM courses c
			WHERE c.slug = $1 AND c.content_status = 'publicado'
		`
	}

	err := s.db.Pool.QueryRow(ctx, query, arg, userID).Scan(
		&c.ID, &c.Slug, &c.Title, &c.Description, &c.LanguageCode, &c.Level, &c.Modality,
		&c.Prerequisites, &c.Objectives, &c.Competencies, &c.DisplayOrder, &c.ContentStatus,
		&c.IsEnrolled, &c.ProgressPercent,
	)
	return c, err
}

func (s *Service) ListUnitsWithLessons(ctx context.Context, courseID uuid.UUID, userID *uuid.UUID) ([]UnitWithLessons, error) {
	var exists bool
	if err := s.db.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM courses WHERE id = $1 AND content_status = 'publicado')`, courseID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, pgx.ErrNoRows
	}

	unitRows, err := s.db.Pool.Query(ctx, `
		SELECT id, course_id, title, description, learning_objectives, application_contexts, display_order, min_mastery_percent
		FROM units
		WHERE course_id = $1 AND content_status = 'publicado'
		ORDER BY display_order ASC
	`, courseID)
	if err != nil {
		return nil, err
	}
	defer unitRows.Close()

	units := []UnitWithLessons{}
	unitIndex := make(map[uuid.UUID]int)
	for unitRows.Next() {
		var u UnitWithLessons
		if err := unitRows.Scan(&u.ID, &u.CourseID, &u.Title, &u.Description, &u.LearningObjectives, &u.ApplicationContexts, &u.DisplayOrder, &u.MinMasteryPercent); err != nil {
			return nil, err
		}
		u.Lessons = []LessonSummary{}
		unitIndex[u.ID] = len(units)
		units = append(units, u)
	}
	if err := unitRows.Err(); err != nil {
		return nil, err
	}

	if len(units) == 0 {
		return units, nil
	}

	lessonRows, err := s.db.Pool.Query(ctx, `
		SELECT
			l.id, l.unit_id, l.title, l.description, l.lesson_type, l.display_order, l.estimated_minutes, l.min_mastery_percent,
			COALESCE(ulp.status, 'locked') AS status,
			COALESCE(ulp.best_score_percent, 0) AS best_score_percent
		FROM lessons l
		JOIN units u ON u.id = l.unit_id
		LEFT JOIN user_lesson_progress ulp ON ulp.lesson_id = l.id AND ulp.user_id = $2
		WHERE u.course_id = $1 AND u.content_status = 'publicado' AND l.content_status = 'publicado'
		ORDER BY u.display_order ASC, l.display_order ASC
	`, courseID, userID)
	if err != nil {
		return nil, err
	}
	defer lessonRows.Close()

	for lessonRows.Next() {
		var unitID uuid.UUID
		var l LessonSummary
		if err := lessonRows.Scan(
			&l.ID, &unitID, &l.Title, &l.Description, &l.LessonType, &l.DisplayOrder, &l.EstimatedMinutes, &l.MinMasteryPercent,
			&l.Status, &l.BestScorePercent,
		); err != nil {
			return nil, err
		}
		if idx, ok := unitIndex[unitID]; ok {
			units[idx].Lessons = append(units[idx].Lessons, l)
		}
	}

	return units, lessonRows.Err()
}

// Enroll matricula o estudante de forma idempotente e desbloqueia a primeira lição publicada do curso.
func (s *Service) Enroll(ctx context.Context, userID, courseID uuid.UUID) error {
	return s.db.WithTx(ctx, func(txCtx context.Context, tx pgx.Tx) error {
		var published bool
		err := tx.QueryRow(txCtx, `SELECT content_status = 'publicado' FROM courses WHERE id = $1`, courseID).Scan(&published)
		if err != nil {
			return err
		}
		if !published {
			return pgx.ErrNoRows
		}

		_, err = tx.Exec(txCtx, `
			INSERT INTO course_enrollments (user_id, course_id)
			VALUES ($1, $2)
			ON CONFLICT (user_id, course_id) DO UPDATE SET last_accessed_at = NOW()
		`, userID, courseID)
		if err != nil {
			return err
		}

		// Desbloqueia a primeira lição publicada da primeira unidade publicada (sem sobrescrever progresso existente).
		var firstLessonID uuid.UUID
		err = tx.QueryRow(txCtx, `
			SELECT l.id
			FROM lessons l
			JOIN units u ON u.id = l.unit_id
			WHERE u.course_id = $1 AND u.content_status = 'publicado' AND l.content_status = 'publicado'
			ORDER BY u.display_order ASC, l.display_order ASC
			LIMIT 1
		`, courseID).Scan(&firstLessonID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}

		_, err = tx.Exec(txCtx, `
			INSERT INTO user_lesson_progress (user_id, lesson_id, status)
			VALUES ($1, $2, 'available')
			ON CONFLICT (user_id, lesson_id) DO NOTHING
		`, userID, firstLessonID)
		return err
	})
}

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) ListCourses(w http.ResponseWriter, r *http.Request) {
	p := response.ParsePagination(r)
	var userID *uuid.UUID
	if u, ok := auth.FromContext(r.Context()); ok {
		userID = &u.ID
	}

	items, total, err := h.svc.ListPublished(r.Context(), userID, r.URL.Query().Get("language_code"), r.URL.Query().Get("level"), p)
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro ao listar cursos", "Não foi possível consultar o catálogo de cursos.")
		return
	}
	response.JSON(w, http.StatusOK, response.NewPaginated(items, p, total))
}

func (h *Handler) GetCourse(w http.ResponseWriter, r *http.Request) {
	var userID *uuid.UUID
	if u, ok := auth.FromContext(r.Context()); ok {
		userID = &u.ID
	}

	c, err := h.svc.GetCourse(r.Context(), chi.URLParam(r, "courseId"), userID)
	if errors.Is(err, pgx.ErrNoRows) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusNotFound, "https://sinaliza.edu/errors/not-found", "Curso não encontrado", "O curso solicitado não existe ou não está publicado.")
		return
	}
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro ao consultar curso", "Não foi possível obter os detalhes do curso.")
		return
	}
	response.JSON(w, http.StatusOK, c)
}

func (h *Handler) ListUnits(w http.ResponseWriter, r *http.Request) {
	courseID, err := uuid.Parse(chi.URLParam(r, "courseId"))
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "ID inválido", "courseId deve ser um UUID válido.")
		return
	}

	var userID *uuid.UUID
	if u, ok := auth.FromContext(r.Context()); ok {
		userID = &u.ID
	}

	units, err := h.svc.ListUnitsWithLessons(r.Context(), courseID, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusNotFound, "https://sinaliza.edu/errors/not-found", "Curso não encontrado", "O curso solicitado não existe ou não está publicado.")
		return
	}
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro ao listar unidades", "Não foi possível carregar as unidades do curso.")
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{"items": units})
}

func (h *Handler) Enroll(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	courseID, err := uuid.Parse(chi.URLParam(r, "courseId"))
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "ID inválido", "courseId deve ser um UUID válido.")
		return
	}

	err = h.svc.Enroll(r.Context(), u.ID, courseID)
	if errors.Is(err, pgx.ErrNoRows) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusNotFound, "https://sinaliza.edu/errors/not-found", "Curso não encontrado", "O curso informado não existe ou não está publicado.")
		return
	}
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro na matrícula", "Não foi possível concluir a matrícula no curso.")
		return
	}

	response.JSON(w, http.StatusCreated, map[string]any{
		"course_id": courseID,
		"enrolled":  true,
	})
}
