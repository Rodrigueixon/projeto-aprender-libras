package middleware

import (
	"log/slog"
	"net/http"

	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/response"
)

// Recoverer intercepta panics em handlers, registra erro estruturado e retorna RFC 7807 sem vazar detalhes internos.
func Recoverer(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					reqID := GetRequestID(r.Context())
					logger.ErrorContext(r.Context(), "http_panic_recovered",
						slog.String("request_id", reqID),
						slog.String("method", r.Method),
						slog.String("path", r.URL.Path),
						slog.Any("panic", rec),
					)
					response.Problem(
						w,
						reqID,
						http.StatusInternalServerError,
						"https://sinaliza.edu/errors/internal",
						"Erro interno do servidor",
						"Ocorreu uma falha inesperada ao processar a requisição.",
					)
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}
