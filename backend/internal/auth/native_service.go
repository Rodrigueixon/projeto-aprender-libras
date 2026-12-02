package auth

import (
	"context"
	"database/sql"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	AccessTokenTTL  = 15 * time.Minute
	RefreshTokenTTL = 7 * 24 * time.Hour

	// Hash dummy pré-computado para mitigar enumeração de e-mail por canal lateral de tempo no login.
	dummyArgon2Hash = "$argon2id$v=19$m=65536,t=2,p=4$MDEyMzQ1Njc4OWFiY2RlZg$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
)

var (
	ErrEmailAlreadyExists = errors.New("este e-mail já está cadastrado")
	ErrInvalidCredentials = errors.New("e-mail ou senha inválidos")
	ErrAccountDisabled    = errors.New("conta desativada")
	ErrInvalidSession     = errors.New("sessão expirada ou revogada")
	ErrValidation         = errors.New("dados de autenticação inválidos")
)

type ValidationFieldError struct {
	Field   string
	Message string
}

type ValidationErrors struct {
	Fields []ValidationFieldError
}

func (e ValidationErrors) Error() string {
	return ErrValidation.Error()
}

type RegisterInput struct {
	Email       string
	Password    string
	DisplayName string
	AcceptTerms bool
}

type LoginInput struct {
	Email    string
	Password string
}

type SessionMeta struct {
	UserAgent string
	IPAddress string
}

type AuthUserSummary struct {
	ID          uuid.UUID `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	Role        string    `json:"role"`
}

type AuthResult struct {
	AccessToken  string          `json:"access_token"`
	TokenType    string          `json:"token_type"`
	ExpiresIn    int             `json:"expires_in"`
	RefreshToken string          `json:"-"`
	User         AuthUserSummary `json:"user"`
}

type NativeService struct {
	db        *database.DB
	jwtSecret []byte
	issuer    string
	audience  string
}

func NewNativeService(db *database.DB, jwtSecret, issuer, audience string) *NativeService {
	return &NativeService{
		db:        db,
		jwtSecret: []byte(strings.TrimSpace(jwtSecret)),
		issuer:    strings.TrimSpace(issuer),
		audience:  strings.TrimSpace(audience),
	}
}

func normalizeEmail(raw string) (string, bool) {
	trimmed := strings.ToLower(strings.TrimSpace(raw))
	if trimmed == "" || len(trimmed) > 254 {
		return "", false
	}
	parsed, err := mail.ParseAddress(trimmed)
	if err != nil || parsed.Address != trimmed {
		return "", false
	}
	return trimmed, true
}

func (s *NativeService) Register(ctx context.Context, input RegisterInput, meta SessionMeta) (AuthResult, error) {
	var fields []ValidationFieldError

	email, ok := normalizeEmail(input.Email)
	if !ok {
		fields = append(fields, ValidationFieldError{Field: "email", Message: "Informe um e-mail válido."})
	}

	displayName := strings.TrimSpace(input.DisplayName)
	if len([]rune(displayName)) < 2 || len([]rune(displayName)) > 80 {
		fields = append(fields, ValidationFieldError{Field: "display_name", Message: "Nome de exibição deve ter entre 2 e 80 caracteres."})
	}

	if err := ValidatePasswordStrength(input.Password); err != nil {
		fields = append(fields, ValidationFieldError{Field: "password", Message: err.Error()})
	}

	if !input.AcceptTerms {
		fields = append(fields, ValidationFieldError{Field: "accept_terms", Message: "É necessário aceitar os termos de uso para criar sua conta."})
	}

	if len(fields) > 0 {
		return AuthResult{}, ValidationErrors{Fields: fields}
	}

	passwordHash, err := HashPassword(input.Password)
	if err != nil {
		return AuthResult{}, err
	}

	rawRefresh, hashRefresh, err := GenerateOpaqueToken()
	if err != nil {
		return AuthResult{}, err
	}

	var user User
	subjectID := "native:" + uuid.NewString()
	expiresAt := time.Now().UTC().Add(RefreshTokenTTL)

	err = s.db.WithTx(ctx, func(txCtx context.Context, tx pgx.Tx) error {
		err := tx.QueryRow(txCtx, `
			INSERT INTO users (auth_subject_id, email, role, is_active, accepted_terms_at, password_hash)
			VALUES ($1, $2, 'student', true, NOW(), $3)
			RETURNING id, auth_subject_id, email, role, is_active
		`, subjectID, email, passwordHash).Scan(&user.ID, &user.AuthSubjectID, &user.Email, &user.Role, &user.IsActive)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return ErrEmailAlreadyExists
			}
			return err
		}

		if _, err := tx.Exec(txCtx, `
			INSERT INTO user_profiles (user_id, display_name)
			VALUES ($1, $2)
		`, user.ID, displayName); err != nil {
			return err
		}

		if _, err := tx.Exec(txCtx, `
			INSERT INTO user_accessibility_preferences (user_id)
			VALUES ($1)
		`, user.ID); err != nil {
			return err
		}

		if _, err := tx.Exec(txCtx, `
			INSERT INTO user_refresh_sessions (user_id, token_hash, expires_at, user_agent, ip_address)
			VALUES ($1, $2, $3, $4, $5)
		`, user.ID, hashRefresh, expiresAt, truncateStr(meta.UserAgent, 255), truncateStr(meta.IPAddress, 64)); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return AuthResult{}, err
	}

	accessToken, err := IssueAccessToken(s.jwtSecret, user, s.issuer, s.audience, AccessTokenTTL)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		AccessToken:  accessToken,
		TokenType:    "Bearer",
		ExpiresIn:    int(AccessTokenTTL.Seconds()),
		RefreshToken: rawRefresh,
		User: AuthUserSummary{
			ID:          user.ID,
			Email:       user.Email,
			DisplayName: displayName,
			Role:        user.Role,
		},
	}, nil
}

func (s *NativeService) Login(ctx context.Context, input LoginInput, meta SessionMeta) (AuthResult, error) {
	email, ok := normalizeEmail(input.Email)
	if !ok || input.Password == "" || len(input.Password) > 128 {
		_, _ = VerifyPassword("invalid-password-timing-pad", dummyArgon2Hash)
		return AuthResult{}, ErrInvalidCredentials
	}

	var user User
	var passwordHash sql.NullString
	var displayName sql.NullString

	err := s.db.Pool.QueryRow(ctx, `
		SELECT u.id, u.auth_subject_id, u.email, u.role, u.is_active, u.password_hash, p.display_name
		FROM users u
		LEFT JOIN user_profiles p ON p.user_id = u.id
		WHERE u.email = $1
	`, email).Scan(&user.ID, &user.AuthSubjectID, &user.Email, &user.Role, &user.IsActive, &passwordHash, &displayName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			_, _ = VerifyPassword(input.Password, dummyArgon2Hash)
			return AuthResult{}, ErrInvalidCredentials
		}
		return AuthResult{}, err
	}

	if !passwordHash.Valid || passwordHash.String == "" {
		_, _ = VerifyPassword(input.Password, dummyArgon2Hash)
		return AuthResult{}, ErrInvalidCredentials
	}

	valid, err := VerifyPassword(input.Password, passwordHash.String)
	if err != nil || !valid {
		return AuthResult{}, ErrInvalidCredentials
	}

	if !user.IsActive {
		return AuthResult{}, ErrAccountDisabled
	}

	rawRefresh, hashRefresh, err := GenerateOpaqueToken()
	if err != nil {
		return AuthResult{}, err
	}

	expiresAt := time.Now().UTC().Add(RefreshTokenTTL)
	if _, err := s.db.Pool.Exec(ctx, `
		INSERT INTO user_refresh_sessions (user_id, token_hash, expires_at, user_agent, ip_address)
		VALUES ($1, $2, $3, $4, $5)
	`, user.ID, hashRefresh, expiresAt, truncateStr(meta.UserAgent, 255), truncateStr(meta.IPAddress, 64)); err != nil {
		return AuthResult{}, err
	}

	accessToken, err := IssueAccessToken(s.jwtSecret, user, s.issuer, s.audience, AccessTokenTTL)
	if err != nil {
		return AuthResult{}, err
	}

	name := strings.TrimSpace(displayName.String)
	if name == "" {
		name = user.Email
	}

	return AuthResult{
		AccessToken:  accessToken,
		TokenType:    "Bearer",
		ExpiresIn:    int(AccessTokenTTL.Seconds()),
		RefreshToken: rawRefresh,
		User: AuthUserSummary{
			ID:          user.ID,
			Email:       user.Email,
			DisplayName: name,
			Role:        user.Role,
		},
	}, nil
}

func (s *NativeService) Refresh(ctx context.Context, rawRefreshToken string, meta SessionMeta) (AuthResult, error) {
	rawRefreshToken = strings.TrimSpace(rawRefreshToken)
	if rawRefreshToken == "" {
		return AuthResult{}, ErrInvalidSession
	}

	tokenHash := HashOpaqueToken(rawRefreshToken)
	newRaw, newHash, err := GenerateOpaqueToken()
	if err != nil {
		return AuthResult{}, err
	}

	var user User
	var displayName sql.NullString
	var reuseDetected bool
	var invalidSession bool

	err = s.db.WithTx(ctx, func(txCtx context.Context, tx pgx.Tx) error {
		var sessionID uuid.UUID
		var expiresAt time.Time
		var revokedAt sql.NullTime

		err := tx.QueryRow(txCtx, `
			SELECT s.id, s.expires_at, s.revoked_at,
			       u.id, u.auth_subject_id, u.email, u.role, u.is_active,
			       p.display_name
			FROM user_refresh_sessions s
			JOIN users u ON u.id = s.user_id
			LEFT JOIN user_profiles p ON p.user_id = u.id
			WHERE s.token_hash = $1
			FOR UPDATE OF s
		`, tokenHash).Scan(
			&sessionID, &expiresAt, &revokedAt,
			&user.ID, &user.AuthSubjectID, &user.Email, &user.Role, &user.IsActive,
			&displayName,
		)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				invalidSession = true
				return nil
			}
			return err
		}

		// Reuso de refresh token revogado indica possível roubo: revoga todas as sessões do usuário.
		if revokedAt.Valid {
			reuseDetected = true
			_, _ = tx.Exec(txCtx, `
				UPDATE user_refresh_sessions
				SET revoked_at = NOW()
				WHERE user_id = $1 AND revoked_at IS NULL
			`, user.ID)
			return nil
		}

		if !user.IsActive || !expiresAt.After(time.Now().UTC()) {
			invalidSession = true
			_, _ = tx.Exec(txCtx, `
				UPDATE user_refresh_sessions
				SET revoked_at = NOW()
				WHERE id = $1 AND revoked_at IS NULL
			`, sessionID)
			return nil
		}

		if _, err := tx.Exec(txCtx, `
			UPDATE user_refresh_sessions
			SET revoked_at = NOW(), last_used_at = NOW()
			WHERE id = $1
		`, sessionID); err != nil {
			return err
		}

		newExpires := time.Now().UTC().Add(RefreshTokenTTL)
		if _, err := tx.Exec(txCtx, `
			INSERT INTO user_refresh_sessions (user_id, token_hash, expires_at, user_agent, ip_address)
			VALUES ($1, $2, $3, $4, $5)
		`, user.ID, newHash, newExpires, truncateStr(meta.UserAgent, 255), truncateStr(meta.IPAddress, 64)); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return AuthResult{}, err
	}
	if reuseDetected || invalidSession {
		return AuthResult{}, ErrInvalidSession
	}

	accessToken, err := IssueAccessToken(s.jwtSecret, user, s.issuer, s.audience, AccessTokenTTL)
	if err != nil {
		return AuthResult{}, err
	}

	name := strings.TrimSpace(displayName.String)
	if name == "" {
		name = user.Email
	}

	return AuthResult{
		AccessToken:  accessToken,
		TokenType:    "Bearer",
		ExpiresIn:    int(AccessTokenTTL.Seconds()),
		RefreshToken: newRaw,
		User: AuthUserSummary{
			ID:          user.ID,
			Email:       user.Email,
			DisplayName: name,
			Role:        user.Role,
		},
	}, nil
}

func (s *NativeService) Logout(ctx context.Context, rawRefreshToken string) error {
	rawRefreshToken = strings.TrimSpace(rawRefreshToken)
	if rawRefreshToken == "" {
		return nil
	}
	tokenHash := HashOpaqueToken(rawRefreshToken)
	_, err := s.db.Pool.Exec(ctx, `
		UPDATE user_refresh_sessions
		SET revoked_at = NOW()
		WHERE token_hash = $1 AND revoked_at IS NULL
	`, tokenHash)
	return err
}

func truncateStr(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max]
}
