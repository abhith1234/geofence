package vehicle

import (
	"errors"
	"net/http"

	"geofence/internal/httpx"
)

type Handler struct{ store *Store }

func NewHandler(store *Store) *Handler { return &Handler{store: store} }

type createResponse struct {
	httpx.Meta
	ID            string `json:"id"`
	VehicleNumber string `json:"vehicle_number"`
	Status        string `json:"status"`
}

type listResponse struct {
	httpx.Meta
	Vehicles   []Vehicle `json:"vehicles"`
	TotalCount int       `json:"total_count"`
}

// Create handles POST /vehicles.
func (h *Handler) Create(r *http.Request) (int, httpx.Timed, error) {
	var req CreateRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		return 0, nil, err
	}
	if err := req.Validate(); err != nil {
		return 0, nil, httpx.BadRequest(err.Error())
	}
	v, err := h.store.Create(r.Context(), req)
	if errors.Is(err, ErrDuplicate) {
		return 0, nil, httpx.Conflict(err.Error())
	}
	if err != nil {
		return 0, nil, err
	}
	return http.StatusCreated, &createResponse{ID: v.ID, VehicleNumber: v.VehicleNumber, Status: v.Status}, nil
}

// List handles GET /vehicles?limit=&offset=.
func (h *Handler) List(r *http.Request) (int, httpx.Timed, error) {
	limit, offset, err := httpx.ParsePage(r, 100, 500)
	if err != nil {
		return 0, nil, err
	}
	vehicles, total, err := h.store.List(r.Context(), limit, offset)
	if err != nil {
		return 0, nil, err
	}
	return http.StatusOK, &listResponse{Vehicles: vehicles, TotalCount: total}, nil
}
