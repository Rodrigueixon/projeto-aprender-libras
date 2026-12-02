package response

import (
	"encoding/json"
	"net/http"
)

// FieldError representa um erro de validação associado a um campo específico.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ProblemDetails segue o padrão RFC 7807 (application/problem+json).
type ProblemDetails struct {
	Type      string       `json:"type"`
	Title     string       `json:"title"`
	Status    int          `json:"status"`
	Detail    string       `json:"detail,omitempty"`
	RequestID string       `json:"request_id,omitempty"`
	Errors    []FieldError `json:"errors,omitempty"`
}

// JSON serializa um payload em JSON com cabeçalho padrão.
func JSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(payload)
}

// Problem escreve uma resposta de erro padronizada conforme RFC 7807.
func Problem(w http.ResponseWriter, requestID string, status int, errType, title, detail string, fieldErrors ...FieldError) {
	w.Header().Set("Content-Type", "application/problem+json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(ProblemDetails{
		Type:      errType,
		Title:     title,
		Status:    status,
		Detail:    detail,
		RequestID: requestID,
		Errors:    fieldErrors,
	})
}
