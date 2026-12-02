package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func signHS256(t *testing.T, secret, sub, email, iss, aud string, exp time.Time) string {
	t.Helper()
	claims := supabaseClaims{
		Email: email,
		UserMetadata: map[string]any{
			"full_name": "Estudante Teste",
		},
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   sub,
			Issuer:    iss,
			Audience:  jwt.ClaimStrings{aud},
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("falha ao assinar JWT: %v", err)
	}
	return signed
}

func TestJWTVerifier_ValidAndInvalidTokens(t *testing.T) {
	const secret = "test-secret-key"
	v := NewJWTVerifier("", secret, "https://auth.sinaliza.local", "authenticated")

	valid := signHS256(t, secret, "sub-123", "aluno@sinaliza.edu", "https://auth.sinaliza.local", "authenticated", time.Now().Add(time.Hour))
	id, err := v.Verify(context.Background(), valid)
	if err != nil {
		t.Fatalf("esperava token válido, obteve erro: %v", err)
	}
	if id.Subject != "sub-123" || id.Email != "aluno@sinaliza.edu" || id.Name != "Estudante Teste" {
		t.Fatalf("identidade inesperada: %+v", id)
	}

	expired := signHS256(t, secret, "sub-123", "aluno@sinaliza.edu", "https://auth.sinaliza.local", "authenticated", time.Now().Add(-time.Minute))
	if _, err := v.Verify(context.Background(), expired); err == nil {
		t.Fatal("esperava erro para token expirado")
	}

	wrongSecret := signHS256(t, "other-secret", "sub-123", "aluno@sinaliza.edu", "https://auth.sinaliza.local", "authenticated", time.Now().Add(time.Hour))
	if _, err := v.Verify(context.Background(), wrongSecret); err == nil {
		t.Fatal("esperava erro para assinatura inválida")
	}
}

func TestRequireRoles(t *testing.T) {
	handler := RequireRoles(RoleAdmin, RoleInstructor)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Estudante bloqueado com 403
	reqStudent := httptest.NewRequest(http.MethodPost, "/api/v1/content/courses", nil)
	reqStudent = reqStudent.WithContext(WithUser(reqStudent.Context(), User{ID: uuid.New(), Role: RoleStudent, IsActive: true}))
	recStudent := httptest.NewRecorder()
	handler.ServeHTTP(recStudent, reqStudent)
	if recStudent.Code != http.StatusForbidden {
		t.Fatalf("estudante recebeu %d, esperava 403", recStudent.Code)
	}

	// Instrutor permitido com 200
	reqInst := httptest.NewRequest(http.MethodPost, "/api/v1/content/courses", nil)
	reqInst = reqInst.WithContext(WithUser(reqInst.Context(), User{ID: uuid.New(), Role: RoleInstructor, IsActive: true}))
	recInst := httptest.NewRecorder()
	handler.ServeHTTP(recInst, reqInst)
	if recInst.Code != http.StatusOK {
		t.Fatalf("instrutor recebeu %d, esperava 200", recInst.Code)
	}
}
