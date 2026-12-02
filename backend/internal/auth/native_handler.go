package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/middleware"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/response"
)

const RefreshCookieName = "sinaliza_refresh_token"

type NativeHandler struct {
	service      *NativeService
	isProduction bool
}

func NewNativeHandler(service *NativeService, isProduction bool) *NativeHandler {
	return &NativeHandler{
		service:      service,
		isProduction: isProduction,
	}
}

type registerRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
	AcceptTerms bool   `json:"accept_terms"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *NativeHandler) Register(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest,
			"https://sinaliza.edu/errors/invalid-json",
			"Corpo da requisição inválido",
			"Envie um JSON válido com e-mail, nome e senha.",
		)
		return
	}

	res, err := h.service.Register(r.Context(), RegisterInput{
		Email:       req.Email,
		Password:    req.Password,
		DisplayName: req.DisplayName,
		AcceptTerms: req.AcceptTerms,
	}, extractMeta(r))
	if err != nil {
		var valErr ValidationErrors
		if errors.As(err, &valErr) {
			fieldErrs := make([]response.FieldError, 0, len(valErr.Fields))
			for _, f := range valErr.Fields {
				fieldErrs = append(fieldErrs, response.FieldError{Field: f.Field, Message: f.Message})
			}
			response.Problem(
				w,
				middleware.GetRequestID(r.Context()),
				http.StatusUnprocessableEntity,
				"https://sinaliza.edu/errors/validation",
				"Dados inválidos",
				"Revise os campos informados.",
				fieldErrs...,
			)
			return
		}
		if errors.Is(err, ErrEmailAlreadyExists) {
			response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusConflict,
				"https://sinaliza.edu/errors/email-conflict",
				"E-mail já cadastrado",
				"Já existe uma conta associada a este e-mail.",
			)
			return
		}
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError,
			"https://sinaliza.edu/errors/internal",
			"Erro interno ao criar conta",
			"Não foi possível concluir o cadastro agora. Tente novamente.",
		)
		return
	}

	h.setRefreshCookie(w, r, res.RefreshToken, int(RefreshTokenTTL.Seconds()))
	response.JSON(w, http.StatusCreated, res)
}

func (h *NativeHandler) Login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest,
			"https://sinaliza.edu/errors/invalid-json",
			"Corpo da requisição inválido",
			"Envie um JSON válido com e-mail e senha.",
		)
		return
	}

	res, err := h.service.Login(r.Context(), LoginInput{
		Email:    req.Email,
		Password: req.Password,
	}, extractMeta(r))
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusUnauthorized,
				"https://sinaliza.edu/errors/invalid-credentials",
				"Credenciais inválidas",
				"E-mail ou senha inválidos.",
			)
			return
		}
		if errors.Is(err, ErrAccountDisabled) {
			response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusForbidden,
				"https://sinaliza.edu/errors/account-disabled",
				"Conta desativada",
				"Esta conta está temporariamente desativada.",
			)
			return
		}
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError,
			"https://sinaliza.edu/errors/internal",
			"Erro interno ao autenticar",
			"Não foi possível concluir o acesso agora.",
		)
		return
	}

	h.setRefreshCookie(w, r, res.RefreshToken, int(RefreshTokenTTL.Seconds()))
	response.JSON(w, http.StatusOK, res)
}

func (h *NativeHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(RefreshCookieName)
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusUnauthorized,
			"https://sinaliza.edu/errors/session-expired",
			"Sessão ausente ou expirada",
			"Faça login novamente para continuar.",
		)
		return
	}

	res, err := h.service.Refresh(r.Context(), cookie.Value, extractMeta(r))
	if err != nil {
		h.clearRefreshCookie(w, r)
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusUnauthorized,
			"https://sinaliza.edu/errors/session-expired",
			"Sessão expirada",
			"Sua sessão expirou ou foi revogada. Entre novamente.",
		)
		return
	}

	h.setRefreshCookie(w, r, res.RefreshToken, int(RefreshTokenTTL.Seconds()))
	response.JSON(w, http.StatusOK, res)
}

func (h *NativeHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(RefreshCookieName); err == nil && strings.TrimSpace(cookie.Value) != "" {
		_ = h.service.Logout(r.Context(), cookie.Value)
	}
	h.clearRefreshCookie(w, r)
	w.WriteHeader(http.StatusNoContent)
}

func (h *NativeHandler) setRefreshCookie(w http.ResponseWriter, r *http.Request, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     RefreshCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.isProduction || r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *NativeHandler) clearRefreshCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     RefreshCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.isProduction || r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
}

func extractMeta(r *http.Request) SessionMeta {
	ip := r.RemoteAddr
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		if first, _, ok := strings.Cut(xff, ","); ok {
			ip = strings.TrimSpace(first)
		} else {
			ip = xff
		}
	}
	return SessionMeta{
		UserAgent: r.UserAgent(),
		IPAddress: ip,
	}
}
