package dictionary

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/database"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/middleware"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/response"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type LibrasMetadata struct {
	Gloss                  string `json:"gloss"`
	HandConfiguration      string `json:"hand_configuration"`
	PointOfArticulation    string `json:"point_of_articulation"`
	MovementType           string `json:"movement_type"`
	PalmOrientation        string `json:"palm_orientation"`
	NonManualExpressions   string `json:"non_manual_expressions"`
	RequiresFullTorsoFrame bool   `json:"requires_full_torso_frame"`
}

type MediaItem struct {
	ID             uuid.UUID `json:"id"`
	MediaType      string    `json:"media_type"`
	Angle          string    `json:"angle"`
	PublicURL      string    `json:"public_url"`
	MimeType       string    `json:"mime_type"`
	DurationMs     *int      `json:"duration_ms,omitempty"`
	SignalerCredit string    `json:"signaler_credit"`
	LicenseType    string    `json:"license_type"`
	IsLoopable     bool      `json:"is_loopable"`
}

type Entry struct {
	ID                 uuid.UUID       `json:"id"`
	CourseID           uuid.UUID       `json:"course_id"`
	CanonicalKey       string          `json:"canonical_key"`
	TermPT             string          `json:"term_pt"`
	Category           string          `json:"category"`
	UsageContext       string          `json:"usage_context"`
	RegionalVariations string          `json:"regional_variations"`
	SourceReference    string          `json:"source_reference"`
	ContentStatus      string          `json:"content_status"`
	ValidatedBy        *string         `json:"validated_by,omitempty"`
	ValidatedAt        *time.Time      `json:"validated_at,omitempty"`
	Libras             *LibrasMetadata `json:"libras,omitempty"`
	Media              []MediaItem     `json:"media,omitempty"`
}

type SearchFilter struct {
	Query               string
	CourseID            *uuid.UUID
	Category            string
	HandConfiguration   string
	PointOfArticulation string
}

type Service struct {
	db *database.DB
}

func NewService(db *database.DB) *Service {
	return &Service{db: db}
}

func (s *Service) Search(ctx context.Context, f SearchFilter, p response.PaginationParams) ([]Entry, int, error) {
	q := strings.TrimSpace(f.Query)
	cat := strings.TrimSpace(f.Category)
	cm := strings.TrimSpace(f.HandConfiguration)
	pa := strings.TrimSpace(f.PointOfArticulation)

	var total int
	err := s.db.Pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM dictionary_entries d
		LEFT JOIN libras_sign_metadata lsm ON lsm.dictionary_entry_id = d.id
		WHERE d.content_status = 'publicado'
		  AND ($1::uuid IS NULL OR d.course_id = $1)
		  AND ($2 = '' OR d.category = $2)
		  AND ($3 = '' OR lsm.hand_configuration = $3)
		  AND ($4 = '' OR lsm.point_of_articulation = $4)
		  AND ($5 = '' OR d.term_pt ILIKE '%' || $5 || '%' OR d.canonical_key ILIKE '%' || $5 || '%' OR COALESCE(lsm.gloss, '') ILIKE '%' || $5 || '%')
	`, f.CourseID, cat, cm, pa, q).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := s.db.Pool.Query(ctx, `
		SELECT
			d.id, d.course_id, d.canonical_key, d.term_pt, d.category, d.usage_context,
			d.regional_variations, d.source_reference, d.content_status, d.validated_by, d.validated_at,
			lsm.gloss, lsm.hand_configuration, lsm.point_of_articulation, lsm.movement_type,
			lsm.palm_orientation, lsm.non_manual_expressions, lsm.requires_full_torso_frame
		FROM dictionary_entries d
		LEFT JOIN libras_sign_metadata lsm ON lsm.dictionary_entry_id = d.id
		WHERE d.content_status = 'publicado'
		  AND ($1::uuid IS NULL OR d.course_id = $1)
		  AND ($2 = '' OR d.category = $2)
		  AND ($3 = '' OR lsm.hand_configuration = $3)
		  AND ($4 = '' OR lsm.point_of_articulation = $4)
		  AND ($5 = '' OR d.term_pt ILIKE '%' || $5 || '%' OR d.canonical_key ILIKE '%' || $5 || '%' OR COALESCE(lsm.gloss, '') ILIKE '%' || $5 || '%')
		ORDER BY d.term_pt ASC
		LIMIT $6 OFFSET $7
	`, f.CourseID, cat, cm, pa, q, p.PageSize, p.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []Entry
	for rows.Next() {
		var e Entry
		var gloss, cmVal, paVal, mov, palm, enm *string
		var fullTorso *bool
		if err := rows.Scan(
			&e.ID, &e.CourseID, &e.CanonicalKey, &e.TermPT, &e.Category, &e.UsageContext,
			&e.RegionalVariations, &e.SourceReference, &e.ContentStatus, &e.ValidatedBy, &e.ValidatedAt,
			&gloss, &cmVal, &paVal, &mov, &palm, &enm, &fullTorso,
		); err != nil {
			return nil, 0, err
		}
		if gloss != nil {
			e.Libras = &LibrasMetadata{
				Gloss:                  *gloss,
				HandConfiguration:      derefStr(cmVal),
				PointOfArticulation:    derefStr(paVal),
				MovementType:           derefStr(mov),
				PalmOrientation:        derefStr(palm),
				NonManualExpressions:   derefStr(enm),
				RequiresFullTorsoFrame: fullTorso != nil && *fullTorso,
			}
		}
		items = append(items, e)
	}
	return items, total, rows.Err()
}

func (s *Service) GetDetail(ctx context.Context, entryID uuid.UUID) (Entry, error) {
	var e Entry
	var gloss, cmVal, paVal, mov, palm, enm *string
	var fullTorso *bool

	err := s.db.Pool.QueryRow(ctx, `
		SELECT
			d.id, d.course_id, d.canonical_key, d.term_pt, d.category, d.usage_context,
			d.regional_variations, d.source_reference, d.content_status, d.validated_by, d.validated_at,
			lsm.gloss, lsm.hand_configuration, lsm.point_of_articulation, lsm.movement_type,
			lsm.palm_orientation, lsm.non_manual_expressions, lsm.requires_full_torso_frame
		FROM dictionary_entries d
		LEFT JOIN libras_sign_metadata lsm ON lsm.dictionary_entry_id = d.id
		WHERE d.id = $1 AND d.content_status = 'publicado'
	`, entryID).Scan(
		&e.ID, &e.CourseID, &e.CanonicalKey, &e.TermPT, &e.Category, &e.UsageContext,
		&e.RegionalVariations, &e.SourceReference, &e.ContentStatus, &e.ValidatedBy, &e.ValidatedAt,
		&gloss, &cmVal, &paVal, &mov, &palm, &enm, &fullTorso,
	)
	if err != nil {
		return Entry{}, err
	}

	if gloss != nil {
		e.Libras = &LibrasMetadata{
			Gloss:                  *gloss,
			HandConfiguration:      derefStr(cmVal),
			PointOfArticulation:    derefStr(paVal),
			MovementType:           derefStr(mov),
			PalmOrientation:        derefStr(palm),
			NonManualExpressions:   derefStr(enm),
			RequiresFullTorsoFrame: fullTorso != nil && *fullTorso,
		}
	}

	mRows, err := s.db.Pool.Query(ctx, `
		SELECT id, media_type, angle, public_url, mime_type, duration_ms, signaler_credit, license_type, is_loopable
		FROM media_assets
		WHERE dictionary_entry_id = $1
		ORDER BY created_at ASC
	`, entryID)
	if err != nil {
		return Entry{}, err
	}
	defer mRows.Close()

	e.Media = []MediaItem{}
	for mRows.Next() {
		var m MediaItem
		if err := mRows.Scan(&m.ID, &m.MediaType, &m.Angle, &m.PublicURL, &m.MimeType, &m.DurationMs, &m.SignalerCredit, &m.LicenseType, &m.IsLoopable); err != nil {
			return Entry{}, err
		}
		e.Media = append(e.Media, m)
	}
	return e, mRows.Err()
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	p := response.ParsePagination(r)
	var courseID *uuid.UUID
	if rawCourse := strings.TrimSpace(r.URL.Query().Get("course_id")); rawCourse != "" {
		parsed, err := uuid.Parse(rawCourse)
		if err != nil {
			response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "Filtro inválido", "course_id deve ser um UUID válido.")
			return
		}
		courseID = &parsed
	}

	items, total, err := h.svc.Search(r.Context(), SearchFilter{
		Query:               r.URL.Query().Get("q"),
		CourseID:            courseID,
		Category:            r.URL.Query().Get("category"),
		HandConfiguration:   r.URL.Query().Get("hand_configuration"),
		PointOfArticulation: r.URL.Query().Get("point_of_articulation"),
	}, p)
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro ao pesquisar dicionário", "Não foi possível consultar o dicionário.")
		return
	}

	response.JSON(w, http.StatusOK, response.NewPaginated(items, p, total))
}

func (h *Handler) GetDetail(w http.ResponseWriter, r *http.Request) {
	entryID, err := uuid.Parse(chi.URLParam(r, "entryId"))
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusBadRequest, "https://sinaliza.edu/errors/validation", "ID inválido", "entryId deve ser um UUID válido.")
		return
	}

	entry, err := h.svc.GetDetail(r.Context(), entryID)
	if errors.Is(err, pgx.ErrNoRows) {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusNotFound, "https://sinaliza.edu/errors/not-found", "Entrada não encontrada", "O sinal solicitado não existe ou não está publicado.")
		return
	}
	if err != nil {
		response.Problem(w, middleware.GetRequestID(r.Context()), http.StatusInternalServerError, "https://sinaliza.edu/errors/internal", "Erro ao carregar entrada", "Não foi possível obter os detalhes do sinal.")
		return
	}

	response.JSON(w, http.StatusOK, entry)
}
