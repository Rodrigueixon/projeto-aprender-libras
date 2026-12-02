package middleware

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSecurityHeadersApplied(t *testing.T) {
	handler := SecurityHeaders(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	handler.ServeHTTP(rec, req)

	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("esperava X-Content-Type-Options: nosniff")
	}
	if rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Error("esperava X-Frame-Options: DENY")
	}
}

func TestCORSAllowAndDeny(t *testing.T) {
	handler := CORS([]string{"http://localhost:3000"})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Origem permitida (preflight)
	reqAllowed := httptest.NewRequest(http.MethodOptions, "/api/v1/version", nil)
	reqAllowed.Header.Set("Origin", "http://localhost:3000")
	recAllowed := httptest.NewRecorder()
	handler.ServeHTTP(recAllowed, reqAllowed)

	if recAllowed.Code != http.StatusNoContent {
		t.Fatalf("preflight status = %d, esperava 204", recAllowed.Code)
	}
	if recAllowed.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3000" {
		t.Error("esperava Access-Control-Allow-Origin para origem autorizada")
	}

	// Origem não autorizada
	reqDenied := httptest.NewRequest(http.MethodGet, "/api/v1/version", nil)
	reqDenied.Header.Set("Origin", "https://evil.example")
	recDenied := httptest.NewRecorder()
	handler.ServeHTTP(recDenied, reqDenied)

	if recDenied.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Error("não deveria emitir Access-Control-Allow-Origin para origem não autorizada")
	}
}

func TestRecovererReturnsProblemJSON(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	handler := RequestID(Recoverer(logger)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("falha simulada")
	})))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/boom", nil)
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, esperava 500", rec.Code)
	}
	if !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/problem+json") {
		t.Fatalf("Content-Type inesperado: %q", rec.Header().Get("Content-Type"))
	}
	if strings.Contains(rec.Body.String(), "falha simulada") {
		t.Error("não deveria vazar mensagem interna do panic na resposta")
	}
}
