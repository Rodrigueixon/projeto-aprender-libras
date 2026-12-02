package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/middleware"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/response"
)

// ReadinessChecker define a verificação de prontidão de dependências essenciais (PostgreSQL).
type ReadinessChecker interface {
	Ping(ctx context.Context) error
}

// BuildInfo contém metadados de versão do serviço.
type BuildInfo struct {
	Service     string `json:"service"`
	APIVersion  string `json:"api_version"`
	Version     string `json:"version"`
	Commit      string `json:"commit"`
	Environment string `json:"environment"`
}

// SystemHandler expõe endpoints operacionais da fundação da API.
type SystemHandler struct {
	checker   ReadinessChecker
	buildInfo BuildInfo
}

// NewSystemHandler cria o handler de endpoints operacionais.
func NewSystemHandler(checker ReadinessChecker, buildInfo BuildInfo) *SystemHandler {
	return &SystemHandler{
		checker:   checker,
		buildInfo: buildInfo,
	}
}

// Healthz responde ao liveness probe indicando que o processo HTTP está ativo.
func (h *SystemHandler) Healthz(w http.ResponseWriter, _ *http.Request) {
	response.JSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

// Readyz responde ao readiness probe validando conectividade com o PostgreSQL.
func (h *SystemHandler) Readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if h.checker == nil {
		response.Problem(
			w,
			middleware.GetRequestID(r.Context()),
			http.StatusServiceUnavailable,
			"https://sinaliza.edu/errors/service-unavailable",
			"Serviço indisponível",
			"Verificador de banco de dados não inicializado.",
		)
		return
	}

	if err := h.checker.Ping(ctx); err != nil {
		response.Problem(
			w,
			middleware.GetRequestID(r.Context()),
			http.StatusServiceUnavailable,
			"https://sinaliza.edu/errors/service-unavailable",
			"Serviço indisponível",
			"Banco de dados PostgreSQL indisponível no momento.",
		)
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"status": "ready",
		"checks": map[string]string{
			"database": "ok",
		},
	})
}

// Version retorna metadados de versão e ambiente da API v1.
func (h *SystemHandler) Version(w http.ResponseWriter, _ *http.Request) {
	response.JSON(w, http.StatusOK, h.buildInfo)
}
