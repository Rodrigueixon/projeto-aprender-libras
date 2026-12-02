package response

import (
	"math"
	"net/http"
	"strconv"
)

// PaginationParams representa os parâmetros normalizados de paginação.
type PaginationParams struct {
	Page     int
	PageSize int
	Offset   int
}

// PaginationMeta descreve metadados de paginação nas respostas de coleção.
type PaginationMeta struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// PaginatedResponse encapsula coleções paginadas da API v1.
type PaginatedResponse[T any] struct {
	Items      []T            `json:"items"`
	Pagination PaginationMeta `json:"pagination"`
}

// ParsePagination lê ?page= e ?page_size= com limites seguros (padrão 20, máximo 100).
func ParsePagination(r *http.Request) PaginationParams {
	page := 1
	pageSize := 20

	if raw := r.URL.Query().Get("page"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v >= 1 {
			page = v
		}
	}
	if raw := r.URL.Query().Get("page_size"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v >= 1 {
			if v > 100 {
				v = 100
			}
			pageSize = v
		}
	}

	return PaginationParams{
		Page:     page,
		PageSize: pageSize,
		Offset:   (page - 1) * pageSize,
	}
}

// NewPaginated constrói uma resposta paginada garantindo slice não-nulo em JSON.
func NewPaginated[T any](items []T, p PaginationParams, total int) PaginatedResponse[T] {
	if items == nil {
		items = []T{}
	}
	totalPages := 0
	if total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(p.PageSize)))
	}
	return PaginatedResponse[T]{
		Items: items,
		Pagination: PaginationMeta{
			Page:       p.Page,
			PageSize:   p.PageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}
}
