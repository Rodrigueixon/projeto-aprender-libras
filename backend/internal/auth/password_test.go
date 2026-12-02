package auth

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("Sinaliza2026!")
	if err != nil {
		t.Fatalf("HashPassword falhou: %v", err)
	}

	ok, err := VerifyPassword("Sinaliza2026!", hash)
	if err != nil || !ok {
		t.Fatalf("esperava verificação válida, ok=%v err=%v", ok, err)
	}

	ok, err = VerifyPassword("SenhaErrada1", hash)
	if err != nil || ok {
		t.Fatalf("esperava falha na senha incorreta, ok=%v err=%v", ok, err)
	}
}

func TestValidatePasswordStrength(t *testing.T) {
	if err := ValidatePasswordStrength("1234567"); err == nil {
		t.Fatal("esperava erro para senha curta")
	}
	if err := ValidatePasswordStrength("apenasletras"); err == nil {
		t.Fatal("esperava erro para senha sem número")
	}
	if err := ValidatePasswordStrength("12345678"); err == nil {
		t.Fatal("esperava erro para senha sem letra")
	}
	if err := ValidatePasswordStrength("Libras2026"); err != nil {
		t.Fatalf("esperava senha válida, erro: %v", err)
	}
}

func TestIssueAndVerifyNativeAccessToken(t *testing.T) {
	secret := "test-native-jwt-secret-key-with-good-entropy"
	u := User{
		ID:            uuid.New(),
		AuthSubjectID: "sub-native-123",
		Email:         "estudante@uesb.br",
		Role:          RoleStudent,
		IsActive:      true,
	}

	tok, err := IssueAccessToken([]byte(secret), u, "sinaliza-api", "authenticated", 15*time.Minute)
	if err != nil {
		t.Fatalf("IssueAccessToken falhou: %v", err)
	}

	verifier := NewJWTVerifier("", secret, "sinaliza-api", "authenticated")
	id, err := verifier.Verify(context.Background(), tok)
	if err != nil {
		t.Fatalf("JWTVerifier falhou ao validar token nativo: %v", err)
	}
	if id.Subject != u.AuthSubjectID || id.Email != u.Email {
		t.Fatalf("identidade inesperada: %+v", id)
	}
}
