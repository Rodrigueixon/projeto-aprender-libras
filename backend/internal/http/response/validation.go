package response

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// DefaultMaxBodyBytes define o limite padrão de payload JSON (1 MB).
const DefaultMaxBodyBytes int64 = 1 << 20

// DecodeJSON decodifica estritamente um corpo JSON, rejeitando campos desconhecidos e payloads excessivos.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64) error {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxBodyBytes
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return errors.New("corpo da requisição vazio")
		}
		return fmt.Errorf("JSON inválido: %w", err)
	}

	// Garante que não existem objetos extras após o JSON principal.
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return errors.New("o corpo da requisição deve conter apenas um objeto JSON")
	}

	return nil
}

// ValidationBag acumula erros de validação de entrada para resposta RFC 7807.
type ValidationBag struct {
	errs []FieldError
}

// Add registra um erro de validação para um campo.
func (v *ValidationBag) Add(field, message string) {
	v.errs = append(v.errs, FieldError{Field: field, Message: message})
}

// HasErrors indica se há pelo menos um erro registrado.
func (v *ValidationBag) HasErrors() bool {
	return len(v.errs) > 0
}

// Errors retorna a lista acumulada de erros de campo.
func (v *ValidationBag) Errors() []FieldError {
	return v.errs
}
