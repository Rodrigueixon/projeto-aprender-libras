package users

import (
	"context"
	"errors"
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

type Profile struct {
	DisplayName      string    `json:"display_name"`
	DailyGoalLessons int       `json:"daily_goal_lessons"`
	Timezone         string    `json:"timezone"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type AccessibilityPreferences struct {
	HighContrast      bool      `json:"high_contrast"`
	ReducedMotion     bool      `json:"reduced_motion"`
	ShowGlossCaptions bool      `json:"show_gloss_captions"`
	DefaultVideoSpeed float64   `json:"default_video_speed"`
	HapticFeedback    bool      `json:"haptic_feedback"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type MeResponse struct {
	ID          uuid.UUID                `json:"id"`
	Email       string                   `json:"email"`
	Role        string                   `json:"role"`
	IsActive    bool                     `json:"is_active"`
	CreatedAt   time.Time                `json:"created_at"`
	Profile     Profile                  `json:"profile"`
	Preferences AccessibilityPreferences `json:"preferences"`
}

type AdminUserItem struct {
	ID          uuid.UUID `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	Role        string    `json:"role"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

type Service struct {
	db *database.DB
}

func NewService(db *database.DB) *Service {
	return &Service{db: db}
}

// ResolveOrProvision garante que todo usuário autenticado no provedor possua registro consistente no PostgreSQL.
func (s *Service) ResolveOrProvision(ctx context.Context, identity auth.Identity) (auth.User, error) {
	var u auth.User
	err := s.db.Pool.QueryRow(ctx, `
		SELECT id, auth_subject_id, email, role, is_active
		FROM users
		WHERE auth_subject_id = $1
	`, identity.Subject).Scan(&u.ID, &u.AuthSubjectID, &u.Email, &u.Role, &u.IsActive)
	if err == nil {
		return u, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return auth.User{}, err
	}

	displayName := strings.TrimSpace(identity.Name)
	if displayName == "" {
		if idx := strings.Index(identity.Email, "@"); idx > 0 {
			displayName = identity.Email[:idx]
		} else {
			displayName = "Estudante"
		}
	}

	email := identity.Email
	if email == "" {
		email = identity.Subject + "@placeholder.local"
	}

	err = s.db.WithTx(ctx, func(txCtx context.Context, tx pgx.Tx) error {
		err := tx.QueryRow(txCtx, `
			INSERT INTO users (auth_subject_id, email, role, is_active, accepted_terms_at)
			VALUES ($1, $2, 'student', true, NOW())
			ON CONFLICT (auth_subject_id) DO UPDATE SET updated_at = NOW()
			RETURNING id, auth_subject_id, email, role, is_active
		`, identity.Subject, email).Scan(&u.ID, &u.AuthSubjectID, &u.Email, &u.Role, &u.IsActive)
		if err != nil {
			return err
		}

		_, err = tx.Exec(txCtx, `
			INSERT INTO user_profiles (user_id, display_name)
			VALUES ($1, $2)
			ON CONFLICT (user_id) DO NOTHING
		`, u.ID, displayName)
		if err != nil {
			return err
		}

		_, err = tx.Exec(txCtx, `
			INSERT INTO user_accessibility_preferences (user_id)
			VALUES ($1)
			ON CONFLICT (user_id) DO NOTHING
		`, u.ID)
		return err
	})
	return u, err
}

func (s *Service) GetMe(ctx context.Context, userID uuid.UUID) (MeResponse, error) {
	var out MeResponse
	err := s.db.Pool.QueryRow(ctx, `
		SELECT
			u.id, u.email, u.role, u.is_active, u.created_at,
			p.display_name, p.daily_goal_lessons, p.timezone, p.updated_at,
			a.high_contrast, a.reduced_motion, a.show_gloss_captions, a.default_video_speed, a.haptic_feedback, a.updated_at
		FROM users u
		JOIN user_profiles p ON p.user_id = u.id
		JOIN user_accessibility_preferences a ON a.user_id = u.id
		WHERE u.id = $1
	`, userID).Scan(
		&out.ID, &out.Email, &out.Role, &out.IsActive, &out.CreatedAt,
		&out.Profile.DisplayName, &out.Profile.DailyGoalLessons, &out.Profile.Timezone, &out.Profile.UpdatedAt,
		&out.Preferences.HighContrast, &out.Preferences.ReducedMotion, &out.Preferences.ShowGlossCaptions,
		&out.Preferences.DefaultVideoSpeed, &out.Preferences.HapticFeedback, &out.Preferences.UpdatedAt,
	)
	return out, err
}

type UpdateProfileInput struct {
	DisplayName      *string `json:"display_name"`
	DailyGoalLessons *int    `json:"daily_goal_lessons"`
	Timezone         *string `json:"timezone"`
}

func (s *Service) UpdateProfile(ctx context.Context, userID uuid.UUID, in UpdateProfileInput) (Profile, error) {
	var p Profile
	err := s.db.Pool.QueryRow(ctx, `
		UPDATE user_profiles
		SET
			display_name = COALESCE($2, display_name),
			daily_goal_lessons = COALESCE($3, daily_goal_lessons),
			timezone = COALESCE($4, timezone),
			updated_at = NOW()
		WHERE user_id = $1
		RETURNING display_name, daily_goal_lessons, timezone, updated_at
	`, userID, in.DisplayName, in.DailyGoalLessons, in.Timezone).Scan(
		&p.DisplayName, &p.DailyGoalLessons, &p.Timezone, &p.UpdatedAt,
	)
	return p, err
}

type UpdatePreferencesInput struct {
	HighContrast      *bool    `json:"high_contrast"`
	ReducedMotion     *bool    `json:"reduced_motion"`
	ShowGlossCaptions *bool    `json:"show_gloss_captions"`
	DefaultVideoSpeed *float64 `json:"default_video_speed"`
	HapticFeedback    *bool    `json:"haptic_feedback"`
}

func (s *Service) UpdatePreferences(ctx context.Context, userID uuid.UUID, in UpdatePreferencesInput) (AccessibilityPreferences, error) {
	var a AccessibilityPreferences
	err := s.db.Pool.QueryRow(ctx, `
		UPDATE user_accessibility_preferences
		SET
			high_contrast = COALESCE($2, high_contrast),
			reduced_motion = COALESCE($3, reduced_motion),
			show_gloss_captions = COALESCE($4, show_gloss_captions),
			default_video_speed = COALESCE($5, default_video_speed),
			haptic_feedback = COALESCE($6, haptic_feedback),
			updated_at = NOW()
		WHERE user_id = $1
		RETURNING high_contrast, reduced_motion, show_gloss_captions, default_video_speed, haptic_feedback, updated_at
	`, userID, in.HighContrast, in.ReducedMotion, in.ShowGlossCaptions, in.DefaultVideoSpeed, in.HapticFeedback).Scan(
		&a.HighContrast, &a.ReducedMotion, &a.ShowGlossCaptions, &a.DefaultVideoSpeed, &a.HapticFeedback, &a.UpdatedAt,
	)
	return a, err
}

func (s *Service) ListAdminUsers(ctx context.Context, p response.PaginationParams) ([]AdminUserItem, int, error) {
	var total int
	if err := s.db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.Pool.Query(ctx, `
		SELECT u.id, u.email, COALESCE(p.display_name, ''), u.role, u.is_active, u.created_at
		FROM users u
		LEFT JOIN user_profiles p ON p.user_id = u.id
		ORDER BY u.created_at DESC
		LIMIT $1 OFFSET $2
	`, p.PageSize, p.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []AdminUserItem
	for rows.Next() {
		var item AdminUserItem
		if err := rows.Scan(&item.ID, &item.Email, &item.DisplayName, &item.Role, &item.IsActive, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

var ErrLastAdmin = errors.New("não é permitido remover o último administrador ativo")

func (s *Service) UpdateUserRole(ctx context.Context, targetID uuid.UUID, newRole string, isActive *bool) error {
	return s.db.WithTx(ctx, func(txCtx context.Context, tx pgx.Tx) error {
		var currentRole string
		var currentActive bool
		err := tx.QueryRow(txCtx, `SELECT role, is_active FROM users WHERE id = $1 FOR UPDATE`, targetID).Scan(&currentRole, &currentActive)
		if err != nil {
			return err
		}

		finalActive := currentActive
		if isActive != nil {
			finalActive = *isActive
		}

		if currentRole == auth.RoleAdmin && (newRole != auth.RoleAdmin || !finalActive) {
			var otherAdmins int
			if err := tx.QueryRow(txCtx, `SELECT COUNT(*) FROM users WHERE role = 'admin' AND is_active = true AND id <> $1`, targetID).Scan(&otherAdmins); err != nil {
				return err
			}
			if otherAdmins == 0 {
				return ErrLastAdmin
			}
		}

		_, err = tx.Exec(txCtx, `
			UPDATE users SET role = $2, is_active = $3, updated_at = NOW()
			WHERE id = $1
		`, targetID, newRole, finalActive)
		return err
	})
}

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	me, err := h.svc.GetMe(r.Context(), u.ID)
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro ao carregar perfil", "Não foi possível obter os dados do usuário.")
		return
	}
	response.JSON(w, http.StatusOK, me)
}

func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	var in UpdateProfileInput
	if err := response.DecodeJSON(w, r, &in, response.DefaultMaxBodyBytes); err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "Payload inválido", err.Error())
		return
	}

	var bag response.ValidationBag
	if in.DisplayName != nil {
		trimmed := strings.TrimSpace(*in.DisplayName)
		if len(trimmed) < 2 || len(trimmed) > 80 {
			bag.Add("display_name", "deve ter entre 2 e 80 caracteres")
		}
		in.DisplayName = &trimmed
	}
	if in.DailyGoalLessons != nil && (*in.DailyGoalLessons < 1 || *in.DailyGoalLessons > 20) {
		bag.Add("daily_goal_lessons", "deve estar entre 1 e 20")
	}
	if bag.HasErrors() {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusUnprocessableEntity, "https://sinaliza.edu/errors/validation", "Dados inválidos", "Corrija os campos indicados.", bag.Errors()...)
		return
	}

	updated, err := h.svc.UpdateProfile(r.Context(), u.ID, in)
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro ao atualizar perfil", "Não foi possível salvar as alterações.")
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

func (h *Handler) UpdatePreferences(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.FromContext(r.Context())
	var in UpdatePreferencesInput
	if err := response.DecodeJSON(w, r, &in, response.DefaultMaxBodyBytes); err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "Payload inválido", err.Error())
		return
	}

	if in.DefaultVideoSpeed != nil {
		s := *in.DefaultVideoSpeed
		if s != 0.5 && s != 0.75 && s != 1.0 {
			response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusUnprocessableEntity, "https://sinaliza.edu/errors/validation", "Velocidade inválida", "Use 0.5, 0.75 ou 1.0.", response.FieldError{Field: "default_video_speed", Message: "valores permitidos: 0.5, 0.75, 1.0"})
			return
		}
	}

	updated, err := h.svc.UpdatePreferences(r.Context(), u.ID, in)
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro ao atualizar preferências", "Não foi possível salvar as preferências de acessibilidade.")
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

func (h *Handler) ListAdminUsers(w http.ResponseWriter, r *http.Request) {
	p := response.ParsePagination(r)
	items, total, err := h.svc.ListAdminUsers(r.Context(), p)
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro interno", "Não foi possível listar usuários.")
		return
	}
	response.JSON(w, http.StatusOK, response.NewPaginated(items, p, total))
}

func (h *Handler) UpdateAdminUserRole(w http.ResponseWriter, r *http.Request) {
	targetID, err := uuid.Parse(chi.URLParam(r, "userId"))
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "ID inválido", "userId deve ser um UUID válido.")
		return
	}

	var in struct {
		Role     string `json:"role"`
		IsActive *bool  `json:"is_active"`
	}
	if err := response.DecodeJSON(w, r, &in, response.DefaultMaxBodyBytes); err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "Payload inválido", err.Error())
		return
	}

	if in.Role != auth.RoleStudent && in.Role != auth.RoleInstructor && in.Role != auth.RoleAdmin {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusUnprocessableEntity, "https://sinaliza.edu/errors/validation", "Papel inválido", "Papéis permitidos: student, instructor, admin.")
		return
	}

	err = h.svc.UpdateUserRole(r.Context(), targetID, in.Role, in.IsActive)
	if errors.Is(err, pgx.ErrNoRows) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusNotFound, "https://sinaliza.edu/errors/not-found", "Usuário não encontrado", "O usuário informado não existe.")
		return
	}
	if errors.Is(err, ErrLastAdmin) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusConflict, "https://sinaliza.edu/errors/conflict", "Operação bloqueada", err.Error())
		return
	}
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro interno", "Não foi possível atualizar o usuário.")
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{"status": "updated"})
}
