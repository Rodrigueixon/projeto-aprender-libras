package progress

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

type CompleteLessonResult struct {
	LessonID         uuid.UUID  `json:"lesson_id"`
	Passed           bool       `json:"passed"`
	ScorePercent     int        `json:"score_percent"`
	MinMastery       int        `json:"min_mastery_percent"`
	NextLessonID     *uuid.UUID `json:"next_lesson_id,omitempty"`
	ScheduledReviews int        `json:"scheduled_reviews"`
}

type CompetencySummary struct {
	CourseID           uuid.UUID `json:"course_id"`
	UnitID             uuid.UUID `json:"unit_id"`
	UnitTitle          string    `json:"unit_title"`
	MasteryPercent     int       `json:"mastery_percent"`
	MasteredItemsCount int       `json:"mastered_items_count"`
	TotalItemsCount    int       `json:"total_items_count"`
	Status             string    `json:"status"`
}

type StudyDay struct {
	Date             string `json:"date"`
	LessonsCompleted int    `json:"lessons_completed"`
	ReviewsCompleted int    `json:"reviews_completed"`
}

type SummaryResponse struct {
	CompletedLessons  int                 `json:"completed_lessons"`
	MasteredItems     int                 `json:"mastered_items"`
	LearningItems     int                 `json:"learning_items"`
	DueReviewsCount   int                 `json:"due_reviews_count"`
	RecentAccuracyPct int                 `json:"recent_accuracy_percent"`
	Competencies      []CompetencySummary `json:"competencies"`
	RecentStudyDays   []StudyDay          `json:"recent_study_days"`
}

type AttemptHistoryItem struct {
	ID         uuid.UUID `json:"id"`
	LessonID   uuid.UUID `json:"lesson_id"`
	ExerciseID uuid.UUID `json:"exercise_id"`
	IsCorrect  bool      `json:"is_correct"`
	CreatedAt  time.Time `json:"created_at"`
}

type Service struct {
	db *database.DB
}

func NewService(db *database.DB) *Service {
	return &Service{db: db}
}

// CompleteLesson calcula o aproveitamento real, desbloqueia a próxima lição, atualiza domínio da unidade e agenda SRS.
func (s *Service) CompleteLesson(ctx context.Context, userID, lessonID uuid.UUID) (CompleteLessonResult, error) {
	var res CompleteLessonResult
	res.LessonID = lessonID

	err := s.db.WithTx(ctx, func(txCtx context.Context, tx pgx.Tx) error {
		var unitID, courseID uuid.UUID
		var lessonOrder, unitOrder, minMastery int
		err := tx.QueryRow(txCtx, `
			SELECT l.unit_id, u.course_id, l.display_order, u.display_order, l.min_mastery_percent
			FROM lessons l
			JOIN units u ON u.id = l.unit_id
			JOIN courses c ON c.id = u.course_id
			WHERE l.id = $1
			  AND l.content_status = 'publicado'
			  AND u.content_status = 'publicado'
			  AND c.content_status = 'publicado'
		`, lessonID).Scan(&unitID, &courseID, &lessonOrder, &unitOrder, &minMastery)
		if err != nil {
			return err
		}
		res.MinMastery = minMastery

		// Calcula aproveitamento a partir do último resultado de cada exercício da lição.
		var totalExercises, correctExercises int
		err = tx.QueryRow(txCtx, `
			WITH latest_attempts AS (
				SELECT DISTINCT ON (exercise_id) exercise_id, is_correct
				FROM user_exercise_attempts
				WHERE user_id = $1 AND lesson_id = $2
				ORDER BY exercise_id, created_at DESC
			)
			SELECT
				(SELECT COUNT(*) FROM exercises WHERE lesson_id = $2) AS total_ex,
				COALESCE((SELECT COUNT(*) FROM latest_attempts WHERE is_correct = true), 0) AS correct_ex
		`, userID, lessonID).Scan(&totalExercises, &correctExercises)
		if err != nil {
			return err
		}

		score := 100
		if totalExercises > 0 {
			score = (correctExercises * 100) / totalExercises
		}
		res.ScorePercent = score
		res.Passed = score >= minMastery

		newStatus := "in_progress"
		var completedAt any = nil
		if res.Passed {
			newStatus = "completed"
			now := time.Now().UTC()
			completedAt = now
		}

		_, err = tx.Exec(txCtx, `
			INSERT INTO user_lesson_progress (user_id, lesson_id, status, best_score_percent, attempts_count, completed_at)
			VALUES ($1, $2, $3, $4, 1, $5)
			ON CONFLICT (user_id, lesson_id) DO UPDATE
			SET
				status = CASE WHEN user_lesson_progress.status = 'completed' THEN 'completed' ELSE $3 END,
				best_score_percent = GREATEST(user_lesson_progress.best_score_percent, $4),
				completed_at = COALESCE(user_lesson_progress.completed_at, $5),
				updated_at = NOW()
		`, userID, lessonID, newStatus, score, completedAt)
		if err != nil {
			return err
		}

		if !res.Passed {
			return nil
		}

		// Desbloqueia a próxima lição publicada (na mesma unidade ou primeira da próxima unidade).
		var nextLessonID uuid.UUID
		err = tx.QueryRow(txCtx, `
			SELECT l.id
			FROM lessons l
			JOIN units u ON u.id = l.unit_id
			WHERE u.course_id = $1
			  AND u.content_status = 'publicado'
			  AND l.content_status = 'publicado'
			  AND (u.display_order > $2 OR (u.display_order = $2 AND l.display_order > $3))
			ORDER BY u.display_order ASC, l.display_order ASC
			LIMIT 1
		`, courseID, unitOrder, lessonOrder).Scan(&nextLessonID)
		if err == nil {
			res.NextLessonID = &nextLessonID
			_, err = tx.Exec(txCtx, `
				INSERT INTO user_lesson_progress (user_id, lesson_id, status)
				VALUES ($1, $2, 'available')
				ON CONFLICT (user_id, lesson_id) DO UPDATE
				SET status = CASE WHEN user_lesson_progress.status = 'locked' THEN 'available' ELSE user_lesson_progress.status END,
				    updated_at = NOW()
			`, userID, nextLessonID)
			if err != nil {
				return err
			}
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}

		// Atualiza domínio de competência da unidade.
		var unitTotal, unitCompleted int
		err = tx.QueryRow(txCtx, `
			SELECT
				COUNT(l.id),
				COUNT(l.id) FILTER (WHERE ulp.status = 'completed')
			FROM lessons l
			LEFT JOIN user_lesson_progress ulp ON ulp.lesson_id = l.id AND ulp.user_id = $1
			WHERE l.unit_id = $2 AND l.content_status = 'publicado'
		`, userID, unitID).Scan(&unitTotal, &unitCompleted)
		if err != nil {
			return err
		}

		masteryPct := 0
		if unitTotal > 0 {
			masteryPct = (unitCompleted * 100) / unitTotal
		}
		compStatus := "in_progress"
		if unitTotal > 0 && unitCompleted == unitTotal {
			compStatus = "mastered"
		}

		_, err = tx.Exec(txCtx, `
			INSERT INTO user_competency_mastery (user_id, course_id, unit_id, mastery_percent, mastered_items_count, total_items_count, status)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (user_id, unit_id) DO UPDATE
			SET mastery_percent = $4, mastered_items_count = $5, total_items_count = $6, status = $7, updated_at = NOW()
		`, userID, courseID, unitID, masteryPct, unitCompleted, unitTotal, compStatus)
		if err != nil {
			return err
		}

		// Registra dia de estudo.
		_, err = tx.Exec(txCtx, `
			INSERT INTO user_study_days (user_id, study_date, lessons_completed)
			VALUES ($1, CURRENT_DATE, 1)
			ON CONFLICT (user_id, study_date) DO UPDATE
			SET lessons_completed = user_study_days.lessons_completed + 1
		`, userID)
		if err != nil {
			return err
		}

		// Agenda sinais praticados na lição no sistema de revisão espaçada (SRS).
		tag, err := tx.Exec(txCtx, `
			INSERT INTO user_review_items (user_id, dictionary_entry_id, ease_factor, interval_days, repetitions, mastery_level, next_review_at)
			SELECT DISTINCT $1::uuid, e.dictionary_entry_id, 2.50, 1, 0, 'learning', NOW()
			FROM exercises e
			WHERE e.lesson_id = $2 AND e.dictionary_entry_id IS NOT NULL
			ON CONFLICT (user_id, dictionary_entry_id) DO NOTHING
		`, userID, lessonID)
		if err != nil {
			return err
		}
		res.ScheduledReviews = int(tag.RowsAffected())
		return nil
	})

	return res, err
}

func (s *Service) GetSummary(ctx context.Context, userID uuid.UUID) (SummaryResponse, error) {
	out := SummaryResponse{
		Competencies:    []CompetencySummary{},
		RecentStudyDays: []StudyDay{},
	}

	_ = s.db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM user_lesson_progress WHERE user_id = $1 AND status = 'completed'`, userID).Scan(&out.CompletedLessons)
	_ = s.db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM user_review_items WHERE user_id = $1 AND mastery_level = 'mastered'`, userID).Scan(&out.MasteredItems)
	_ = s.db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM user_review_items WHERE user_id = $1 AND mastery_level <> 'mastered'`, userID).Scan(&out.LearningItems)
	_ = s.db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM user_review_items WHERE user_id = $1 AND next_review_at <= NOW()`, userID).Scan(&out.DueReviewsCount)
	_ = s.db.Pool.QueryRow(ctx, `
		SELECT COALESCE(ROUND(100.0 * COUNT(*) FILTER (WHERE is_correct) / NULLIF(COUNT(*), 0))::int, 0)
		FROM (
			SELECT is_correct FROM user_exercise_attempts WHERE user_id = $1 ORDER BY created_at DESC LIMIT 50
		) recent
	`, userID).Scan(&out.RecentAccuracyPct)

	cRows, err := s.db.Pool.Query(ctx, `
		SELECT ucm.course_id, ucm.unit_id, u.title, ucm.mastery_percent, ucm.mastered_items_count, ucm.total_items_count, ucm.status
		FROM user_competency_mastery ucm
		JOIN units u ON u.id = ucm.unit_id
		WHERE ucm.user_id = $1
		ORDER BY u.display_order ASC
	`, userID)
	if err != nil {
		return out, err
	}
	defer cRows.Close()
	for cRows.Next() {
		var c CompetencySummary
		if err := cRows.Scan(&c.CourseID, &c.UnitID, &c.UnitTitle, &c.MasteryPercent, &c.MasteredItemsCount, &c.TotalItemsCount, &c.Status); err != nil {
			return out, err
		}
		out.Competencies = append(out.Competencies, c)
	}

	dRows, err := s.db.Pool.Query(ctx, `
		SELECT TO_CHAR(study_date, 'YYYY-MM-DD'), lessons_completed, reviews_completed
		FROM user_study_days
		WHERE user_id = $1 AND study_date >= CURRENT_DATE - INTERVAL '14 days'
		ORDER BY study_date DESC
	`, userID)
	if err != nil {
		return out, err
	}
	defer dRows.Close()
	for dRows.Next() {
		var d StudyDay
		if err := dRows.Scan(&d.Date, &d.LessonsCompleted, &d.ReviewsCompleted); err != nil {
			return out, err
		}
		out.RecentStudyDays = append(out.RecentStudyDays, d)
	}

	return out, nil
}

func (s *Service) ListHistory(ctx context.Context, userID uuid.UUID, p response.PaginationParams) ([]AttemptHistoryItem, int, error) {
	var total int
	if err := s.db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM user_exercise_attempts WHERE user_id = $1`, userID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.Pool.Query(ctx, `
		SELECT id, lesson_id, exercise_id, is_correct, created_at
		FROM user_exercise_attempts
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, p.PageSize, p.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []AttemptHistoryItem
	for rows.Next() {
		var item AttemptHistoryItem
		if err := rows.Scan(&item.ID, &item.LessonID, &item.ExerciseID, &item.IsCorrect, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) CompleteLesson(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	lessonID, err := uuid.Parse(chi.URLParam(r, "lessonId"))
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "ID inválido", "lessonId deve ser um UUID válido.")
		return
	}

	res, err := h.svc.CompleteLesson(r.Context(), u.ID, lessonID)
	if errors.Is(err, pgx.ErrNoRows) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusNotFound, "https://sinaliza.edu/errors/not-found", "Lição não encontrada", "A lição informada não existe ou não está publicada.")
		return
	}
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro ao concluir lição", "Não foi possível registrar a conclusão da lição.")
		return
	}
	response.JSON(w, http.StatusOK, res)
}

func (h *Handler) GetSummary(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	summary, err := h.svc.GetSummary(r.Context(), u.ID)
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro ao consultar progresso", "Não foi possível carregar o resumo de domínio.")
		return
	}
	response.JSON(w, http.StatusOK, summary)
}

func (h *Handler) GetHistory(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	p := response.ParsePagination(r)
	items, total, err := h.svc.ListHistory(r.Context(), u.ID, p)
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro ao consultar histórico", "Não foi possível recuperar o histórico de tentativas.")
		return
	}
	response.JSON(w, http.StatusOK, response.NewPaginated(items, p, total))
}
