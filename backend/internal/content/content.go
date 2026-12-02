package content

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/auth"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/database"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/middleware"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/response"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrForbiddenCourse   = errors.New("instrutor não autorizado para este curso")
	ErrInvalidTransition = errors.New("transição de status editorial não permitida")
)

type Service struct {
	db *database.DB
}

func NewService(db *database.DB) *Service {
	return &Service{db: db}
}

// ensureCourseAccess valida que admin ou instrutor vinculado ao curso pode alterá-lo.
func (s *Service) ensureCourseAccess(ctx context.Context, user auth.User, courseID uuid.UUID) error {
	if user.Role == auth.RoleAdmin {
		return nil
	}
	var allowed bool
	err := s.db.Pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM course_instructors WHERE course_id = $1 AND user_id = $2
		) OR EXISTS(
			SELECT 1 FROM courses WHERE id = $1 AND created_by = $2
		)
	`, courseID, user.ID).Scan(&allowed)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrForbiddenCourse
	}
	return nil
}

type CreateCourseInput struct {
	Slug          string `json:"slug"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	LanguageCode  string `json:"language_code"`
	Level         string `json:"level"`
	Modality      string `json:"modality"`
	Prerequisites string `json:"prerequisites"`
	Objectives    string `json:"objectives"`
	Competencies  string `json:"competencies"`
	DisplayOrder  int    `json:"display_order"`
}

func (s *Service) CreateCourse(ctx context.Context, user auth.User, in CreateCourseInput) (uuid.UUID, error) {
	if in.Modality == "" {
		in.Modality = "visual_spatial"
	}
	if in.DisplayOrder <= 0 {
		in.DisplayOrder = 1
	}

	var id uuid.UUID
	err := s.db.WithTx(ctx, func(txCtx context.Context, tx pgx.Tx) error {
		if err := tx.QueryRow(txCtx, `
			INSERT INTO courses (slug, title, description, language_code, level, modality, prerequisites, objectives, competencies, display_order, content_status, created_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'rascunho', $11)
			RETURNING id
		`, in.Slug, in.Title, in.Description, in.LanguageCode, in.Level, in.Modality, in.Prerequisites, in.Objectives, in.Competencies, in.DisplayOrder, user.ID).Scan(&id); err != nil {
			return err
		}

		_, err := tx.Exec(txCtx, `
			INSERT INTO course_instructors (course_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING
		`, id, user.ID)
		return err
	})
	return id, err
}

func (s *Service) UpdateCourse(ctx context.Context, user auth.User, courseID uuid.UUID, in CreateCourseInput) error {
	if err := s.ensureCourseAccess(ctx, user, courseID); err != nil {
		return err
	}
	tag, err := s.db.Pool.Exec(ctx, `
		UPDATE courses
		SET title = $2, description = $3, language_code = $4, level = $5,
		    prerequisites = $6, objectives = $7, competencies = $8, updated_at = NOW()
		WHERE id = $1
	`, courseID, in.Title, in.Description, in.LanguageCode, in.Level, in.Prerequisites, in.Objectives, in.Competencies)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (s *Service) AssignInstructor(ctx context.Context, courseID, instructorID uuid.UUID) error {
	_, err := s.db.Pool.Exec(ctx, `
		INSERT INTO course_instructors (course_id, user_id)
		VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`, courseID, instructorID)
	return err
}

type CreateUnitInput struct {
	Title               string `json:"title"`
	Description         string `json:"description"`
	LearningObjectives  string `json:"learning_objectives"`
	ApplicationContexts string `json:"application_contexts"`
	DisplayOrder        int    `json:"display_order"`
	MinMasteryPercent   int    `json:"min_mastery_percent"`
}

func (s *Service) CreateUnit(ctx context.Context, user auth.User, courseID uuid.UUID, in CreateUnitInput) (uuid.UUID, error) {
	if err := s.ensureCourseAccess(ctx, user, courseID); err != nil {
		return uuid.Nil, err
	}
	if in.MinMasteryPercent == 0 {
		in.MinMasteryPercent = 80
	}
	var id uuid.UUID
	err := s.db.Pool.QueryRow(ctx, `
		INSERT INTO units (course_id, title, description, learning_objectives, application_contexts, display_order, min_mastery_percent, content_status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'rascunho')
		RETURNING id
	`, courseID, in.Title, in.Description, in.LearningObjectives, in.ApplicationContexts, in.DisplayOrder, in.MinMasteryPercent).Scan(&id)
	return id, err
}

type CreateLessonInput struct {
	Title             string `json:"title"`
	Description       string `json:"description"`
	Introduction      string `json:"introduction"`
	Explanation       string `json:"explanation"`
	LessonType        string `json:"lesson_type"`
	DisplayOrder      int    `json:"display_order"`
	EstimatedMinutes  int    `json:"estimated_minutes"`
	MinMasteryPercent int    `json:"min_mastery_percent"`
}

func (s *Service) CreateLesson(ctx context.Context, user auth.User, unitID uuid.UUID, in CreateLessonInput) (uuid.UUID, error) {
	var courseID uuid.UUID
	if err := s.db.Pool.QueryRow(ctx, `SELECT course_id FROM units WHERE id = $1`, unitID).Scan(&courseID); err != nil {
		return uuid.Nil, err
	}
	if err := s.ensureCourseAccess(ctx, user, courseID); err != nil {
		return uuid.Nil, err
	}
	if in.LessonType == "" {
		in.LessonType = "standard"
	}
	if in.EstimatedMinutes == 0 {
		in.EstimatedMinutes = 5
	}
	if in.MinMasteryPercent == 0 {
		in.MinMasteryPercent = 80
	}

	var id uuid.UUID
	err := s.db.Pool.QueryRow(ctx, `
		INSERT INTO lessons (unit_id, title, description, introduction, explanation, lesson_type, display_order, estimated_minutes, min_mastery_percent, content_status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 'rascunho')
		RETURNING id
	`, unitID, in.Title, in.Description, in.Introduction, in.Explanation, in.LessonType, in.DisplayOrder, in.EstimatedMinutes, in.MinMasteryPercent).Scan(&id)
	return id, err
}

type CreateDictionaryInput struct {
	CourseID           uuid.UUID `json:"course_id"`
	CanonicalKey       string    `json:"canonical_key"`
	TermPT             string    `json:"term_pt"`
	Category           string    `json:"category"`
	UsageContext       string    `json:"usage_context"`
	RegionalVariations string    `json:"regional_variations"`
	SourceReference    string    `json:"source_reference"`
	Libras             *struct {
		Gloss                  string `json:"gloss"`
		HandConfiguration      string `json:"hand_configuration"`
		PointOfArticulation    string `json:"point_of_articulation"`
		MovementType           string `json:"movement_type"`
		PalmOrientation        string `json:"palm_orientation"`
		NonManualExpressions   string `json:"non_manual_expressions"`
		RequiresFullTorsoFrame *bool  `json:"requires_full_torso_frame"`
	} `json:"libras"`
}

func (s *Service) CreateDictionaryEntry(ctx context.Context, user auth.User, in CreateDictionaryInput) (uuid.UUID, error) {
	if err := s.ensureCourseAccess(ctx, user, in.CourseID); err != nil {
		return uuid.Nil, err
	}

	var id uuid.UUID
	err := s.db.WithTx(ctx, func(txCtx context.Context, tx pgx.Tx) error {
		if err := tx.QueryRow(txCtx, `
			INSERT INTO dictionary_entries (course_id, canonical_key, term_pt, category, usage_context, regional_variations, source_reference, content_status, created_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7, 'rascunho', $8)
			RETURNING id
		`, in.CourseID, in.CanonicalKey, in.TermPT, in.Category, in.UsageContext, in.RegionalVariations, in.SourceReference, user.ID).Scan(&id); err != nil {
			return err
		}

		if in.Libras != nil {
			fullTorso := true
			if in.Libras.RequiresFullTorsoFrame != nil {
				fullTorso = *in.Libras.RequiresFullTorsoFrame
			}
			_, err := tx.Exec(txCtx, `
				INSERT INTO libras_sign_metadata (dictionary_entry_id, gloss, hand_configuration, point_of_articulation, movement_type, palm_orientation, non_manual_expressions, requires_full_torso_frame)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			`, id, in.Libras.Gloss, in.Libras.HandConfiguration, in.Libras.PointOfArticulation, in.Libras.MovementType, in.Libras.PalmOrientation, in.Libras.NonManualExpressions, fullTorso)
			if err != nil {
				return err
			}
		}
		return nil
	})
	return id, err
}

type StudioCourseItem struct {
	ID            uuid.UUID `json:"id"`
	Slug          string    `json:"slug"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	LanguageCode  string    `json:"language_code"`
	Level         string    `json:"level"`
	ContentStatus string    `json:"content_status"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (s *Service) ListAuthorizedCourses(ctx context.Context, user auth.User, p response.PaginationParams) ([]StudioCourseItem, int, error) {
	var total int
	var err error
	if user.Role == auth.RoleAdmin {
		err = s.db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM courses`).Scan(&total)
	} else {
		err = s.db.Pool.QueryRow(ctx, `
			SELECT COUNT(*)
			FROM courses c
			WHERE c.created_by = $1 OR EXISTS (
				SELECT 1 FROM course_instructors ci WHERE ci.course_id = c.id AND ci.user_id = $1
			)
		`, user.ID).Scan(&total)
	}
	if err != nil {
		return nil, 0, err
	}

	var rows pgx.Rows
	if user.Role == auth.RoleAdmin {
		rows, err = s.db.Pool.Query(ctx, `
			SELECT id, slug, title, description, language_code, level, content_status, updated_at
			FROM courses
			ORDER BY updated_at DESC
			LIMIT $1 OFFSET $2
		`, p.PageSize, p.Offset)
	} else {
		rows, err = s.db.Pool.Query(ctx, `
			SELECT c.id, c.slug, c.title, c.description, c.language_code, c.level, c.content_status, c.updated_at
			FROM courses c
			WHERE c.created_by = $1 OR EXISTS (
				SELECT 1 FROM course_instructors ci WHERE ci.course_id = c.id AND ci.user_id = $1
			)
			ORDER BY c.updated_at DESC
			LIMIT $2 OFFSET $3
		`, user.ID, p.PageSize, p.Offset)
	}
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []StudioCourseItem
	for rows.Next() {
		var item StudioCourseItem
		if err := rows.Scan(&item.ID, &item.Slug, &item.Title, &item.Description, &item.LanguageCode, &item.Level, &item.ContentStatus, &item.UpdatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (s *Service) UpdateUnit(ctx context.Context, user auth.User, unitID uuid.UUID, in CreateUnitInput) error {
	var courseID uuid.UUID
	if err := s.db.Pool.QueryRow(ctx, `SELECT course_id FROM units WHERE id = $1`, unitID).Scan(&courseID); err != nil {
		return err
	}
	if err := s.ensureCourseAccess(ctx, user, courseID); err != nil {
		return err
	}
	if in.MinMasteryPercent == 0 {
		in.MinMasteryPercent = 80
	}
	_, err := s.db.Pool.Exec(ctx, `
		UPDATE units
		SET title = $2, description = $3, learning_objectives = $4, application_contexts = $5,
		    min_mastery_percent = $6, updated_at = NOW()
		WHERE id = $1
	`, unitID, in.Title, in.Description, in.LearningObjectives, in.ApplicationContexts, in.MinMasteryPercent)
	return err
}

func (s *Service) UpdateLesson(ctx context.Context, user auth.User, lessonID uuid.UUID, in CreateLessonInput) error {
	var courseID uuid.UUID
	if err := s.db.Pool.QueryRow(ctx, `SELECT u.course_id FROM lessons l JOIN units u ON u.id = l.unit_id WHERE l.id = $1`, lessonID).Scan(&courseID); err != nil {
		return err
	}
	if err := s.ensureCourseAccess(ctx, user, courseID); err != nil {
		return err
	}
	if in.EstimatedMinutes == 0 {
		in.EstimatedMinutes = 5
	}
	if in.MinMasteryPercent == 0 {
		in.MinMasteryPercent = 80
	}
	_, err := s.db.Pool.Exec(ctx, `
		UPDATE lessons
		SET title = $2, description = $3, introduction = $4, explanation = $5,
		    estimated_minutes = $6, min_mastery_percent = $7, updated_at = NOW()
		WHERE id = $1
	`, lessonID, in.Title, in.Description, in.Introduction, in.Explanation, in.EstimatedMinutes, in.MinMasteryPercent)
	return err
}

type CreateMediaInput struct {
	CourseID          *uuid.UUID `json:"course_id"`
	DictionaryEntryID *uuid.UUID `json:"dictionary_entry_id"`
	MediaType         string     `json:"media_type"`
	Angle             string     `json:"angle"`
	StorageKey        string     `json:"storage_key"`
	PublicURL         string     `json:"public_url"`
	MimeType          string     `json:"mime_type"`
	SizeBytes         int64      `json:"size_bytes"`
	DurationMs        *int       `json:"duration_ms"`
	SignalerCredit    string     `json:"signaler_credit"`
	LicenseType       string     `json:"license_type"`
	ConsentReference  string     `json:"consent_reference"`
	IsLoopable        *bool      `json:"is_loopable"`
	Version           int        `json:"version"`
	ReplacesMediaID   *uuid.UUID `json:"replaces_media_id"`
}

func (s *Service) RegisterMedia(ctx context.Context, user auth.User, in CreateMediaInput) (uuid.UUID, error) {
	if in.CourseID != nil {
		if err := s.ensureCourseAccess(ctx, user, *in.CourseID); err != nil {
			return uuid.Nil, err
		}
	}
	if in.Angle == "" {
		in.Angle = "front"
	}
	loopable := true
	if in.IsLoopable != nil {
		loopable = *in.IsLoopable
	}
	version := in.Version
	if version <= 0 {
		version = 1
	}

	var id uuid.UUID
	err := s.db.Pool.QueryRow(ctx, `
		INSERT INTO media_assets (course_id, dictionary_entry_id, media_type, angle, storage_key, public_url, mime_type, size_bytes, duration_ms, signaler_credit, license_type, consent_reference, is_loopable, version, replaces_media_id, uploaded_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		RETURNING id
	`, in.CourseID, in.DictionaryEntryID, in.MediaType, in.Angle, in.StorageKey, in.PublicURL, in.MimeType, in.SizeBytes, in.DurationMs, in.SignalerCredit, in.LicenseType, in.ConsentReference, loopable, version, in.ReplacesMediaID, user.ID).Scan(&id)
	return id, err
}

type CreateExerciseOptionInput struct {
	OptionText          *string    `json:"option_text"`
	MediaAssetID        *uuid.UUID `json:"media_asset_id"`
	IsCorrect           bool       `json:"is_correct"`
	FeedbackExplanation string     `json:"feedback_explanation"`
	DisplayOrder        int        `json:"display_order"`
}

type CreateExerciseInput struct {
	DictionaryEntryID *uuid.UUID                  `json:"dictionary_entry_id"`
	MediaAssetID      *uuid.UUID                  `json:"media_asset_id"`
	ExerciseType      string                      `json:"exercise_type"`
	Prompt            string                      `json:"prompt"`
	ShowGlossHint     bool                        `json:"show_gloss_hint"`
	DisplayOrder      int                         `json:"display_order"`
	Config            json.RawMessage             `json:"config"`
	Options           []CreateExerciseOptionInput `json:"options"`
}

func (s *Service) CreateExercise(ctx context.Context, user auth.User, lessonID uuid.UUID, in CreateExerciseInput) (uuid.UUID, error) {
	var courseID uuid.UUID
	if err := s.db.Pool.QueryRow(ctx, `
		SELECT u.course_id FROM lessons l JOIN units u ON u.id = l.unit_id WHERE l.id = $1
	`, lessonID).Scan(&courseID); err != nil {
		return uuid.Nil, err
	}
	if err := s.ensureCourseAccess(ctx, user, courseID); err != nil {
		return uuid.Nil, err
	}

	cfg := in.Config
	if len(cfg) == 0 {
		cfg = json.RawMessage(`{}`)
	}

	var exID uuid.UUID
	err := s.db.WithTx(ctx, func(txCtx context.Context, tx pgx.Tx) error {
		if err := tx.QueryRow(txCtx, `
			INSERT INTO exercises (lesson_id, dictionary_entry_id, media_asset_id, exercise_type, prompt, show_gloss_hint, display_order, config_json)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id
		`, lessonID, in.DictionaryEntryID, in.MediaAssetID, in.ExerciseType, in.Prompt, in.ShowGlossHint, in.DisplayOrder, cfg).Scan(&exID); err != nil {
			return err
		}

		for _, opt := range in.Options {
			_, err := tx.Exec(txCtx, `
				INSERT INTO exercise_options (exercise_id, option_text, media_asset_id, is_correct, feedback_explanation, display_order)
				VALUES ($1, $2, $3, $4, $5, $6)
			`, exID, opt.OptionText, opt.MediaAssetID, opt.IsCorrect, opt.FeedbackExplanation, opt.DisplayOrder)
			if err != nil {
				return err
			}
		}
		return nil
	})
	return exID, err
}

// resolveEntityCourseID descobre o course_id dono de uma entidade para verificação de autorização de instrutor.
func (s *Service) resolveEntityCourseID(ctx context.Context, entityType string, entityID uuid.UUID) (uuid.UUID, error) {
	switch entityType {
	case "course":
		return entityID, nil
	case "unit":
		var courseID uuid.UUID
		err := s.db.Pool.QueryRow(ctx, `SELECT course_id FROM units WHERE id = $1`, entityID).Scan(&courseID)
		return courseID, err
	case "lesson":
		var courseID uuid.UUID
		err := s.db.Pool.QueryRow(ctx, `SELECT u.course_id FROM lessons l JOIN units u ON u.id = l.unit_id WHERE l.id = $1`, entityID).Scan(&courseID)
		return courseID, err
	case "dictionary_entry":
		var courseID uuid.UUID
		err := s.db.Pool.QueryRow(ctx, `SELECT course_id FROM dictionary_entries WHERE id = $1`, entityID).Scan(&courseID)
		return courseID, err
	default:
		return uuid.Nil, fmt.Errorf("entity_type inválido: %q", entityType)
	}
}

// TransitionStatus executa o fluxo editorial rigoroso: rascunho -> em_revisao -> validado -> publicado / arquivado.
func (s *Service) TransitionStatus(ctx context.Context, user auth.User, entityType string, entityID uuid.UUID, targetStatus, validatedBy, notes string) error {
	tableName, err := entityTable(entityType)
	if err != nil {
		return err
	}

	courseID, err := s.resolveEntityCourseID(ctx, entityType, entityID)
	if err != nil {
		return err
	}
	if err := s.ensureCourseAccess(ctx, user, courseID); err != nil {
		return err
	}

	return s.db.WithTx(ctx, func(txCtx context.Context, tx pgx.Tx) error {
		var currentStatus string
		err := tx.QueryRow(txCtx, fmt.Sprintf(`SELECT content_status FROM %s WHERE id = $1 FOR UPDATE`, tableName), entityID).Scan(&currentStatus)
		if err != nil {
			return err
		}

		if !isAllowedTransition(currentStatus, targetStatus) {
			return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, currentStatus, targetStatus)
		}

		if entityType == "dictionary_entry" && targetStatus == "validado" {
			if strings.TrimSpace(validatedBy) == "" {
				return errors.New("validated_by é obrigatório ao validar uma entrada do dicionário")
			}
			_, err = tx.Exec(txCtx, `
				UPDATE dictionary_entries
				SET content_status = $2, validated_by = $3, validated_at = NOW(), updated_at = NOW()
				WHERE id = $1
			`, entityID, targetStatus, strings.TrimSpace(validatedBy))
		} else {
			_, err = tx.Exec(txCtx, fmt.Sprintf(`UPDATE %s SET content_status = $2, updated_at = NOW() WHERE id = $1`, tableName), entityID, targetStatus)
		}
		if err != nil {
			return err
		}

		_, err = tx.Exec(txCtx, `
			INSERT INTO content_publication_history (entity_type, entity_id, from_status, to_status, actor_user_id, notes)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, entityType, entityID, currentStatus, targetStatus, user.ID, strings.TrimSpace(notes))
		return err
	})
}

type PublicationHistoryItem struct {
	ID          uuid.UUID  `json:"id"`
	EntityType  string     `json:"entity_type"`
	EntityID    uuid.UUID  `json:"entity_id"`
	FromStatus  string     `json:"from_status"`
	ToStatus    string     `json:"to_status"`
	ActorUserID *uuid.UUID `json:"actor_user_id,omitempty"`
	Notes       string     `json:"notes"`
	CreatedAt   time.Time  `json:"created_at"`
}

func (s *Service) ListHistory(ctx context.Context, p response.PaginationParams) ([]PublicationHistoryItem, int, error) {
	var total int
	if err := s.db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM content_publication_history`).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.Pool.Query(ctx, `
		SELECT id, entity_type, entity_id, from_status, to_status, actor_user_id, notes, created_at
		FROM content_publication_history
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, p.PageSize, p.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []PublicationHistoryItem
	for rows.Next() {
		var item PublicationHistoryItem
		if err := rows.Scan(&item.ID, &item.EntityType, &item.EntityID, &item.FromStatus, &item.ToStatus, &item.ActorUserID, &item.Notes, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func entityTable(entityType string) (string, error) {
	switch entityType {
	case "course":
		return "courses", nil
	case "unit":
		return "units", nil
	case "lesson":
		return "lessons", nil
	case "dictionary_entry":
		return "dictionary_entries", nil
	default:
		return "", fmt.Errorf("entity_type inválido: %q", entityType)
	}
}

func isAllowedTransition(from, to string) bool {
	switch from {
	case "rascunho":
		return to == "em_revisao" || to == "arquivado"
	case "em_revisao":
		return to == "validado" || to == "rascunho"
	case "validado":
		return to == "publicado" || to == "em_revisao" || to == "arquivado"
	case "publicado":
		return to == "em_revisao" || to == "arquivado"
	case "arquivado":
		return to == "rascunho"
	default:
		return false
	}
}

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) CreateCourse(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	var in CreateCourseInput
	if err := response.DecodeJSON(w, r, &in, response.DefaultMaxBodyBytes); err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "Payload inválido", err.Error())
		return
	}
	if strings.TrimSpace(in.Slug) == "" || strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.LanguageCode) == "" || strings.TrimSpace(in.Level) == "" {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusUnprocessableEntity, "https://sinaliza.edu/errors/validation", "Campos obrigatórios ausentes", "Informe slug, title, language_code e level.")
		return
	}
	id, err := h.svc.CreateCourse(r.Context(), u, in)
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusConflict, "https://sinaliza.edu/errors/conflict", "Erro ao criar curso", err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, map[string]any{"id": id, "content_status": "rascunho"})
}

func (h *Handler) UpdateCourse(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	courseID, err := uuid.Parse(chi.URLParam(r, "courseId"))
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "ID inválido", "courseId inválido.")
		return
	}
	var in CreateCourseInput
	if err := response.DecodeJSON(w, r, &in, response.DefaultMaxBodyBytes); err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "Payload inválido", err.Error())
		return
	}
	err = h.svc.UpdateCourse(r.Context(), u, courseID, in)
	if errors.Is(err, ErrForbiddenCourse) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusForbidden, "https://sinaliza.edu/errors/forbidden", "Sem acesso ao curso", err.Error())
		return
	}
	if errors.Is(err, pgx.ErrNoRows) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusNotFound, "https://sinaliza.edu/errors/not-found", "Curso não encontrado", "Curso inexistente.")
		return
	}
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro ao atualizar curso", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *Handler) AssignInstructor(w http.ResponseWriter, r *http.Request) {
	courseID, err := uuid.Parse(chi.URLParam(r, "courseId"))
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "ID inválido", "courseId inválido.")
		return
	}
	var in struct {
		UserID uuid.UUID `json:"user_id"`
	}
	if err := response.DecodeJSON(w, r, &in, response.DefaultMaxBodyBytes); err != nil || in.UserID == uuid.Nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "Payload inválido", "Informe user_id válido.")
		return
	}
	if err := h.svc.AssignInstructor(r.Context(), courseID, in.UserID); err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro ao vincular instrutor", err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, map[string]any{"course_id": courseID, "user_id": in.UserID})
}

func (h *Handler) CreateUnit(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	courseID, err := uuid.Parse(chi.URLParam(r, "courseId"))
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "ID inválido", "courseId inválido.")
		return
	}
	var in CreateUnitInput
	if err := response.DecodeJSON(w, r, &in, response.DefaultMaxBodyBytes); err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "Payload inválido", err.Error())
		return
	}
	id, err := h.svc.CreateUnit(r.Context(), u, courseID, in)
	if errors.Is(err, ErrForbiddenCourse) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusForbidden, "https://sinaliza.edu/errors/forbidden", "Sem acesso ao curso", err.Error())
		return
	}
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusUnprocessableEntity, "https://sinaliza.edu/errors/validation", "Erro ao criar unidade", err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, map[string]any{"id": id, "content_status": "rascunho"})
}

func (h *Handler) CreateLesson(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	unitID, err := uuid.Parse(chi.URLParam(r, "unitId"))
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "ID inválido", "unitId inválido.")
		return
	}
	var in CreateLessonInput
	if err := response.DecodeJSON(w, r, &in, response.DefaultMaxBodyBytes); err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "Payload inválido", err.Error())
		return
	}
	id, err := h.svc.CreateLesson(r.Context(), u, unitID, in)
	if errors.Is(err, ErrForbiddenCourse) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusForbidden, "https://sinaliza.edu/errors/forbidden", "Sem acesso ao curso", err.Error())
		return
	}
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusUnprocessableEntity, "https://sinaliza.edu/errors/validation", "Erro ao criar lição", err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, map[string]any{"id": id, "content_status": "rascunho"})
}

func (h *Handler) CreateDictionaryEntry(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	var in CreateDictionaryInput
	if err := response.DecodeJSON(w, r, &in, response.DefaultMaxBodyBytes); err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "Payload inválido", err.Error())
		return
	}
	if in.CourseID == uuid.Nil || strings.TrimSpace(in.CanonicalKey) == "" || strings.TrimSpace(in.TermPT) == "" {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusUnprocessableEntity, "https://sinaliza.edu/errors/validation", "Campos obrigatórios ausentes", "Informe course_id, canonical_key e term_pt.")
		return
	}
	id, err := h.svc.CreateDictionaryEntry(r.Context(), u, in)
	if errors.Is(err, ErrForbiddenCourse) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusForbidden, "https://sinaliza.edu/errors/forbidden", "Sem acesso ao curso", err.Error())
		return
	}
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusUnprocessableEntity, "https://sinaliza.edu/errors/validation", "Erro ao criar entrada", err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, map[string]any{"id": id, "content_status": "rascunho"})
}

func (h *Handler) RegisterMedia(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	var in CreateMediaInput
	if err := response.DecodeJSON(w, r, &in, response.DefaultMaxBodyBytes); err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "Payload inválido", err.Error())
		return
	}
	if strings.TrimSpace(in.LicenseType) == "" || strings.TrimSpace(in.StorageKey) == "" || strings.TrimSpace(in.PublicURL) == "" {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusUnprocessableEntity, "https://sinaliza.edu/errors/validation", "Metadados obrigatórios ausentes", "Informe storage_key, public_url e license_type.")
		return
	}
	if in.MediaType == "video" && (in.MimeType != "video/webm" && in.MimeType != "video/mp4") {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusUnprocessableEntity, "https://sinaliza.edu/errors/validation", "MIME inválido", "Vídeos devem ser video/webm ou video/mp4.")
		return
	}
	if in.MediaType == "video" && in.SizeBytes > 10*1024*1024 {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusUnprocessableEntity, "https://sinaliza.edu/errors/validation", "Arquivo muito grande", "Vídeos devem ter no máximo 10 MB.")
		return
	}

	id, err := h.svc.RegisterMedia(r.Context(), u, in)
	if errors.Is(err, ErrForbiddenCourse) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusForbidden, "https://sinaliza.edu/errors/forbidden", "Sem acesso ao curso", err.Error())
		return
	}
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusUnprocessableEntity, "https://sinaliza.edu/errors/validation", "Erro ao registrar mídia", err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (h *Handler) CreateExercise(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	lessonID, err := uuid.Parse(chi.URLParam(r, "lessonId"))
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "ID inválido", "lessonId inválido.")
		return
	}
	var in CreateExerciseInput
	if err := response.DecodeJSON(w, r, &in, response.DefaultMaxBodyBytes); err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "Payload inválido", err.Error())
		return
	}
	if in.ExerciseType != "structure_ordering" {
		hasCorrect := false
		for _, o := range in.Options {
			if strings.TrimSpace(o.FeedbackExplanation) == "" {
				response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusUnprocessableEntity, "https://sinaliza.edu/errors/validation", "Feedback obrigatório", "Toda alternativa deve possuir feedback_explanation.")
				return
			}
			if o.IsCorrect {
				hasCorrect = true
			}
		}
		if !hasCorrect {
			response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusUnprocessableEntity, "https://sinaliza.edu/errors/validation", "Alternativa correta ausente", "Informe ao menos uma alternativa correta.")
			return
		}
	}

	id, err := h.svc.CreateExercise(r.Context(), u, lessonID, in)
	if errors.Is(err, ErrForbiddenCourse) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusForbidden, "https://sinaliza.edu/errors/forbidden", "Sem acesso ao curso", err.Error())
		return
	}
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusUnprocessableEntity, "https://sinaliza.edu/errors/validation", "Erro ao criar exercício", err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (h *Handler) SubmitReview(w http.ResponseWriter, r *http.Request) {
	h.handleTransition(w, r, "em_revisao")
}

func (h *Handler) ValidateContent(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	entityType := chi.URLParam(r, "entityType")
	entityID, err := uuid.Parse(chi.URLParam(r, "entityId"))
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "ID inválido", "entityId inválido.")
		return
	}
	var in struct {
		Approved    bool   `json:"approved"`
		ValidatedBy string `json:"validated_by"`
		Notes       string `json:"notes"`
	}
	if err := response.DecodeJSON(w, r, &in, response.DefaultMaxBodyBytes); err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "Payload inválido", err.Error())
		return
	}
	target := "rascunho"
	if in.Approved {
		target = "validado"
	}
	err = h.svc.TransitionStatus(r.Context(), u, entityType, entityID, target, in.ValidatedBy, in.Notes)
	if errors.Is(err, pgx.ErrNoRows) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusNotFound, "https://sinaliza.edu/errors/not-found", "Conteúdo não encontrado", "Registro inexistente.")
		return
	}
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusUnprocessableEntity, "https://sinaliza.edu/errors/validation", "Transição inválida", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"content_status": target})
}

func (h *Handler) ListCourses(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	p := response.ParsePagination(r)
	items, total, err := h.svc.ListAuthorizedCourses(r.Context(), u, p)
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro ao listar cursos", "Não foi possível carregar os cursos autorizados.")
		return
	}
	response.JSON(w, http.StatusOK, response.NewPaginated(items, p, total))
}

func (h *Handler) UpdateUnit(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	unitID, err := uuid.Parse(chi.URLParam(r, "unitId"))
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "ID inválido", "unitId inválido.")
		return
	}
	var in CreateUnitInput
	if err := response.DecodeJSON(w, r, &in, response.DefaultMaxBodyBytes); err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "Payload inválido", err.Error())
		return
	}
	err = h.svc.UpdateUnit(r.Context(), u, unitID, in)
	if errors.Is(err, ErrForbiddenCourse) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusForbidden, "https://sinaliza.edu/errors/forbidden", "Sem acesso ao curso", err.Error())
		return
	}
	if errors.Is(err, pgx.ErrNoRows) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusNotFound, "https://sinaliza.edu/errors/not-found", "Unidade não encontrada", "Unidade inexistente.")
		return
	}
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro ao atualizar unidade", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *Handler) UpdateLesson(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	lessonID, err := uuid.Parse(chi.URLParam(r, "lessonId"))
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "ID inválido", "lessonId inválido.")
		return
	}
	var in CreateLessonInput
	if err := response.DecodeJSON(w, r, &in, response.DefaultMaxBodyBytes); err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "Payload inválido", err.Error())
		return
	}
	err = h.svc.UpdateLesson(r.Context(), u, lessonID, in)
	if errors.Is(err, ErrForbiddenCourse) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusForbidden, "https://sinaliza.edu/errors/forbidden", "Sem acesso ao curso", err.Error())
		return
	}
	if errors.Is(err, pgx.ErrNoRows) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusNotFound, "https://sinaliza.edu/errors/not-found", "Lição não encontrada", "Lição inexistente.")
		return
	}
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro ao atualizar lição", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *Handler) ArchiveContent(w http.ResponseWriter, r *http.Request) {
	h.handleTransition(w, r, "arquivado")
}

func (h *Handler) PublishContent(w http.ResponseWriter, r *http.Request) {
	h.handleTransition(w, r, "publicado")
}

func (h *Handler) handleTransition(w http.ResponseWriter, r *http.Request, target string) {
	u, _ := auth.FromContext(r.Context())
	entityType := chi.URLParam(r, "entityType")
	entityID, err := uuid.Parse(chi.URLParam(r, "entityId"))
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "ID inválido", "entityId inválido.")
		return
	}
	var in struct {
		Notes string `json:"notes"`
	}
	_ = response.DecodeJSON(w, r, &in, response.DefaultMaxBodyBytes)

	err = h.svc.TransitionStatus(r.Context(), u, entityType, entityID, target, "", in.Notes)
	if errors.Is(err, ErrForbiddenCourse) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusForbidden, "https://sinaliza.edu/errors/forbidden", "Sem acesso ao curso", err.Error())
		return
	}
	if errors.Is(err, pgx.ErrNoRows) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusNotFound, "https://sinaliza.edu/errors/not-found", "Conteúdo não encontrado", "Registro inexistente.")
		return
	}
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusUnprocessableEntity, "https://sinaliza.edu/errors/validation", "Transição inválida", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"content_status": target})
}

func (h *Handler) ListHistory(w http.ResponseWriter, r *http.Request) {
	p := response.ParsePagination(r)
	items, total, err := h.svc.ListHistory(r.Context(), p)
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro ao listar histórico", "Não foi possível consultar o histórico editorial.")
		return
	}
	response.JSON(w, http.StatusOK, response.NewPaginated(items, p, total))
}
