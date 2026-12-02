package auth

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Identity representa a identidade verificada criptograficamente a partir do JWT do provedor.
type Identity struct {
	Subject string
	Email   string
	Name    string
}

// Verifier define a fronteira desacoplada de validação de tokens (ADR-002).
type Verifier interface {
	Verify(ctx context.Context, tokenString string) (Identity, error)
}

var (
	ErrInvalidToken = errors.New("token inválido ou expirado")
	ErrUnconfigured = errors.New("verificador JWT não configurado")
)

// JWTVerifier valida tokens emitidos pelo Supabase Auth via JWKS (RS256/ES256) ou segredo simétrico (HS256).
type JWTVerifier struct {
	jwksURL   string
	jwtSecret []byte
	issuer    string
	audience  string
	client    *http.Client

	mu        sync.RWMutex
	keys      map[string]any
	fetchedAt time.Time
	cacheTTL  time.Duration
}

// NewJWTVerifier cria um verificador JWT compatível com Supabase Auth.
func NewJWTVerifier(jwksURL, jwtSecret, issuer, audience string) *JWTVerifier {
	return &JWTVerifier{
		jwksURL:   strings.TrimSpace(jwksURL),
		jwtSecret: []byte(strings.TrimSpace(jwtSecret)),
		issuer:    strings.TrimSpace(issuer),
		audience:  strings.TrimSpace(audience),
		client:    &http.Client{Timeout: 5 * time.Second},
		keys:      make(map[string]any),
		cacheTTL:  10 * time.Minute,
	}
}

type supabaseClaims struct {
	Email        string         `json:"email"`
	UserMetadata map[string]any `json:"user_metadata"`
	jwt.RegisteredClaims
}

// Verify valida assinatura, expiração, emissor, audiência e subject do JWT.
func (v *JWTVerifier) Verify(ctx context.Context, tokenString string) (Identity, error) {
	if v.jwksURL == "" && len(v.jwtSecret) == 0 {
		return Identity{}, ErrUnconfigured
	}

	parserOpts := []jwt.ParserOption{
		jwt.WithValidMethods([]string{"HS256", "RS256", "ES256"}),
		jwt.WithExpirationRequired(),
	}
	if v.issuer != "" {
		parserOpts = append(parserOpts, jwt.WithIssuer(v.issuer))
	}
	if v.audience != "" {
		parserOpts = append(parserOpts, jwt.WithAudience(v.audience))
	}

	claims := &supabaseClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		switch t.Method.(type) {
		case *jwt.SigningMethodHMAC:
			if len(v.jwtSecret) == 0 {
				return nil, fmt.Errorf("HS256 não habilitado")
			}
			return v.jwtSecret, nil
		case *jwt.SigningMethodRSA, *jwt.SigningMethodECDSA:
			if v.jwksURL == "" {
				return nil, fmt.Errorf("JWKS não configurado")
			}
			kid, _ := t.Header["kid"].(string)
			return v.getKey(ctx, kid)
		default:
			return nil, fmt.Errorf("algoritmo não suportado: %v", t.Header["alg"])
		}
	}, parserOpts...)

	if err != nil || !token.Valid {
		return Identity{}, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}

	sub := strings.TrimSpace(claims.Subject)
	if sub == "" {
		return Identity{}, fmt.Errorf("%w: subject ausente", ErrInvalidToken)
	}

	name := ""
	if claims.UserMetadata != nil {
		if rawName, ok := claims.UserMetadata["full_name"].(string); ok {
			name = strings.TrimSpace(rawName)
		} else if rawName, ok := claims.UserMetadata["name"].(string); ok {
			name = strings.TrimSpace(rawName)
		}
	}

	return Identity{
		Subject: sub,
		Email:   strings.TrimSpace(strings.ToLower(claims.Email)),
		Name:    name,
	}, nil
}

func (v *JWTVerifier) getKey(ctx context.Context, kid string) (any, error) {
	v.mu.RLock()
	fresh := time.Since(v.fetchedAt) < v.cacheTTL
	key, found := v.keys[kid]
	v.mu.RUnlock()

	if fresh && found {
		return key, nil
	}

	if err := v.refreshJWKS(ctx); err != nil {
		return nil, err
	}

	v.mu.RLock()
	defer v.mu.RUnlock()
	key, found = v.keys[kid]
	if !found {
		return nil, fmt.Errorf("chave JWKS não encontrada para kid=%q", kid)
	}
	return key, nil
}

type jwksDocument struct {
	Keys []jwkKey `json:"keys"`
}

type jwkKey struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
	N   string `json:"n"`
	E   string `json:"e"`
}

func (v *JWTVerifier) refreshJWKS(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.jwksURL, nil)
	if err != nil {
		return err
	}
	resp, err := v.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("JWKS retornou HTTP %d", resp.StatusCode)
	}

	var doc jwksDocument
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return err
	}

	parsed := make(map[string]any, len(doc.Keys))
	for _, k := range doc.Keys {
		pub, err := parseJWK(k)
		if err == nil && k.Kid != "" {
			parsed[k.Kid] = pub
		}
	}

	v.mu.Lock()
	v.keys = parsed
	v.fetchedAt = time.Now()
	v.mu.Unlock()
	return nil
}

func parseJWK(k jwkKey) (any, error) {
	switch k.Kty {
	case "RSA":
		nBytes, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil {
			return nil, err
		}
		eBytes, err := base64.RawURLEncoding.DecodeString(k.E)
		if err != nil {
			return nil, err
		}
		e := 0
		for _, b := range eBytes {
			e = e<<8 + int(b)
		}
		return &rsa.PublicKey{N: new(big.Int).SetBytes(nBytes), E: e}, nil
	case "EC":
		if k.Crv != "P-256" {
			return nil, fmt.Errorf("curva EC não suportada: %s", k.Crv)
		}
		xBytes, err := base64.RawURLEncoding.DecodeString(k.X)
		if err != nil {
			return nil, err
		}
		yBytes, err := base64.RawURLEncoding.DecodeString(k.Y)
		if err != nil {
			return nil, err
		}
		return &ecdsa.PublicKey{
			Curve: elliptic.P256(),
			X:     new(big.Int).SetBytes(xBytes),
			Y:     new(big.Int).SetBytes(yBytes),
		}, nil
	default:
		return nil, fmt.Errorf("tipo JWK não suportado: %s", k.Kty)
	}
}
