package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProblemWritesRFC7807(t *testing.T) {
	rec := httptest.NewRecorder()
	Problem(
		rec,
		"req-123",
		http.StatusBadRequest,
		"https://sinaliza.edu/errors/validation",
		"Dados inválidos",
		"Um ou mais campos são inválidos.",
		FieldError{Field: "email", Message: "obrigatório"},
	)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, esperava 400", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/problem+json") {
		t.Fatalf("Content-Type = %q, esperava application/problem+json", ct)
	}

	var got ProblemDetails
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("falha ao decodificar ProblemDetails: %v", err)
	}
	if got.RequestID != "req-123" || len(got.Errors) != 1 || got.Errors[0].Field != "email" {
		t.Fatalf("ProblemDetails inesperado: %+v", got)
	}
}

func TestDecodeJSONRejectsUnknownFields(t *testing.T) {
	type sample struct {
		Name string `json:"name"`
	}

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"ok","extra":1}`))
	rec := httptest.NewRecorder()

	var dst sample
	if err := DecodeJSON(rec, req, &dst, DefaultMaxBodyBytes); err == nil {
		t.Fatal("esperava erro ao receber campo desconhecido")
	}
}
