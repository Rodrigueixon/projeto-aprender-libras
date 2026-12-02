package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/middleware"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/response"
	"github.com/google/uuid"
)

const (
	RoleStudent    = "student"
	RoleInstructor = "instructor"
	RoleAdmin      = "admin"
)

// User representa o usuário autenticado resolvido no PostgreSQL de negócio (fonte de verdade de ID e Role).
type User struct {
	ID            uuid.UUID
	AuthSubjectID string
	Email         string
	Role          string
	IsActive      bool
}

// UserResolver busca ou provisiona o usuário de negócio a partir da identidade verificada do JWT.
type UserResolver interface {
	ResolveOrProvision(ctx context.Context, identity Identity) (User, error)
}

type userContextKey struct{}

// WithUser anexa o usuário autenticado ao contexto (útil também em testes).
func WithUser(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, userContextKey{}, u)
}

// FromContext extrai o usuário autenticado do contexto.
func FromContext(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(userContextKey{}).(User)
	return u, ok
}

// Middleware encapsula a autenticação JWT e controle de acesso RBAC.
type Middleware struct {
	verifier Verifier
	resolver UserResolver
}

// NewMiddleware cria o middleware de autenticação e autorização.
func NewMiddleware(verifier Verifier, resolver UserResolver) *Middleware {
	return &Middleware{
		verifier: verifier,
		resolver: resolver,
	}
}

// Authenticate exige Bearer JWT válido e usuário ativo no PostgreSQL.
func (m *Middleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := extractBearerToken(r.Header.Get("Authorization"))
		if !ok {
			response.Problem(
				w,
				middleware.GetRequestID(r.Context()),
				http.StatusUnauthorized,
				"https://sinaliza.edu/errors/unauthorized",
				"Autenticação obrigatória",
				"Informe um token Bearer válido no cabeçalho Authorization.",
			)
			return
		}

		user, status, msg := m.resolveToken(r.Context(), token)
		if status != 0 {
			errType := "https://sinaliza.edu/errors/unauthorized"
			title := "Não autenticado"
			if status == http.StatusForbidden {
				errType = "https://sinaliza.edu/errors/forbidden"
				title = "Acesso negado"
			}
			response.Problem(w, middleware.GetRequestID(r.Context()), status, errType, title, msg)
			return
		}

		next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), user)))
	})
}

// OptionalAuthenticate anexa o usuário ao contexto quando houver Bearer token; falha 401 se o token enviado for inválido.
func (m *Middleware) OptionalAuthenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
		if authHeader == "" {
			next.ServeHTTP(w, r)
			return
		}

		token, ok := extractBearerToken(authHeader)
		if !ok {
			response.Problem(
				w,
				middleware.GetRequestID(r.Context()),
				http.StatusUnauthorized,
				"https://sinaliza.edu/errors/unauthorized",
				"Token inválido",
				"Cabeçalho Authorization malformado.",
			)
			return
		}

		user, status, msg := m.resolveToken(r.Context(), token)
		if status != 0 {
			response.Problem(w, middleware.GetRequestID(r.Context()), status, "https://sinaliza.edu/errors/unauthorized", "Não autenticado", msg)
			return
		}

		next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), user)))
	})
}

// RequireRoles garante que o papel armazenado no PostgreSQL corresponda a um dos papéis permitidos.
func RequireRoles(allowed ...string) func(http.Handler) http.Handler {
	set := make(map[string]struct{}, len(allowed))
	for _, role := range allowed {
		set[role] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := FromContext(r.Context())
			if !ok {
				response.Problem(
					w,
					middleware.GetRequestID(r.Context()),
					http.StatusUnauthorized,
					"https://sinaliza.edu/errors/unauthorized",
					"Autenticação obrigatória",
					"Usuário não autenticado.",
				)
				return
			}

			if _, permitted := set[user.Role]; !permitted {
				response.Problem(
					w,
					middleware.GetRequestID(r.Context()),
					http.StatusForbidden,
					"https://sinaliza.edu/errors/forbidden",
					"Permissão insuficiente",
					"Seu papel de acesso não tem permissão para esta operação.",
				)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func (m *Middleware) resolveToken(ctx context.Context, token string) (User, int, string) {
	if m.verifier == nil || m.resolver == nil {
		return User{}, http.StatusInternalServerError, "Serviço de autenticação não inicializado."
	}

	identity, err := m.verifier.Verify(ctx, token)
	if err != nil {
		return User{}, http.StatusUnauthorized, "Token de acesso inválido ou expirado."
	}

	user, err := m.resolver.ResolveOrProvision(ctx, identity)
	if err != nil {
		return User{}, http.StatusInternalServerError, "Falha ao resolver identidade do usuário."
	}

	if !user.IsActive {
		return User{}, http.StatusForbidden, "Conta desativada."
	}

	return user, 0, ""
}

func extractBearerToken(header string) (string, bool) {
	parts := strings.SplitN(strings.TrimSpace(header), " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", false
	}
	token := strings.TrimSpace(parts[1])
	if token == "" {
		return "", false
	}
	return token, true
}
