package geofence

import (
	"errors"
	"net/http"

	"geofence/internal/httpx"
)

type Handler struct{ store *Store }

func NewHandler(store *Store) *Handler { return &Handler{store: store} }

type createResponse struct {
	httpx.Meta
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

type listResponse struct {
	httpx.Meta
	Geofences  []Geofence `json:"geofences"`
	TotalCount int        `json:"total_count"`
}

// Create handles POST /geofences.
func (h *Handler) Create(r *http.Request) (int, httpx.Timed, error) {
	var req CreateRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		return 0, nil, err
	}
	if err := req.Validate(); err != nil {
		return 0, nil, httpx.BadRequest(err.Error())
	}
	g, err := h.store.Create(r.Context(), req)
	if errors.Is(err, ErrInvalidPolygon) {
		return 0, nil, httpx.BadRequest(err.Error())
	}
	if err != nil {
		return 0, nil, err
	}
	return http.StatusCreated, &createResponse{ID: g.ID, Name: g.Name, Status: "active"}, nil
}

// List handles GET /geofences?category=&limit=&offset=.
func (h *Handler) List(r *http.Request) (int, httpx.Timed, error) {
	category := r.URL.Query().Get("category")
	if category != "" && !validCategories[category] {
		return 0, nil, httpx.BadRequest("unknown category filter: " + category)
	}
	limit, offset, err := httpx.ParsePage(r, 100, 500)
	if err != nil {
		return 0, nil, err
	}
	geofences, total, err := h.store.List(r.Context(), category, limit, offset)
	if err != nil {
		return 0, nil, err
	}
	return http.StatusOK, &listResponse{Geofences: geofences, TotalCount: total}, nil
}
