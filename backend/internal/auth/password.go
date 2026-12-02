package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/argon2"
)

const (
	argonMemoryKiB uint32 = 64 * 1024 // 64 MiB (OWASP)
	argonTime      uint32 = 2
	argonThreads   uint8  = 4
	argonKeyLen    uint32 = 32
	argonSaltLen          = 16
)

var (
	ErrWeakPassword     = errors.New("a senha deve ter entre 8 e 128 caracteres, com pelo menos uma letra e um número")
	ErrInvalidHashState = errors.New("hash de senha em formato inválido")
)

// ValidatePasswordStrength valida política mínima de senha antes de gerar hash Argon2id.
func ValidatePasswordStrength(password string) error {
	if len(password) < 8 || len(password) > 128 {
		return ErrWeakPassword
	}
	var hasLetter, hasDigit bool
	for _, r := range password {
		if unicode.IsLetter(r) {
			hasLetter = true
		}
		if unicode.IsDigit(r) {
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return ErrWeakPassword
	}
	return nil
}

// HashPassword gera um hash Argon2id seguro com salt aleatório de 128 bits no formato PHC.
func HashPassword(password string) (string, error) {
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("falha ao gerar salt criptográfico: %w", err)
	}

	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemoryKiB, argonThreads, argonKeyLen)
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemoryKiB, argonTime, argonThreads, b64Salt, b64Hash), nil
}

// VerifyPassword compara a senha informada com o hash PHC Argon2id em tempo constante.
func VerifyPassword(password, encodedHash string) (bool, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, ErrInvalidHashState
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, ErrInvalidHashState
	}

	var memory uint32
	var timeCost uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &timeCost, &threads); err != nil {
		return false, ErrInvalidHashState
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, ErrInvalidHashState
	}
	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, ErrInvalidHashState
	}

	computed := argon2.IDKey([]byte(password), salt, timeCost, memory, threads, uint32(len(expectedHash)))
	return subtle.ConstantTimeCompare(computed, expectedHash) == 1, nil
}

// GenerateOpaqueToken cria um refresh token criptograficamente aleatório (256 bits) e seu digest SHA-256.
func GenerateOpaqueToken() (raw string, hashHex string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("falha ao gerar token opaco: %w", err)
	}
	raw = base64.RawURLEncoding.EncodeToString(buf)
	hashHex = HashOpaqueToken(raw)
	return raw, hashHex, nil
}

// HashOpaqueToken calcula o SHA-256 hexadecimal do token para armazenamento seguro no banco.
func HashOpaqueToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

type nativeClaims struct {
	Email string `json:"email"`
	Role  string `json:"role"`
	jwt.RegisteredClaims
}

// IssueAccessToken assina um JWT HS256 de curta duração para o usuário autenticado.
func IssueAccessToken(secret []byte, user User, issuer, audience string, ttl time.Duration) (string, error) {
	if len(secret) == 0 {
		return "", ErrUnconfigured
	}
	now := time.Now().UTC()
	iss := strings.TrimSpace(issuer)
	if iss == "" {
		iss = "sinaliza-api"
	}
	aud := strings.TrimSpace(audience)
	if aud == "" {
		aud = "authenticated"
	}

	subject := user.AuthSubjectID
	if subject == "" {
		subject = user.ID.String()
	}

	claims := nativeClaims{
		Email: user.Email,
		Role:  user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   subject,
			Issuer:    iss,
			Audience:  jwt.ClaimStrings{aud},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			ID:        uuid.NewString(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}
