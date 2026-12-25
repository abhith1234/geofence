// Package violation serves the historical geofence entry/exit events.
package violation

import (
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"geofence/internal/httpx"
)

type Violation struct {
	ID            string    `json:"id"`
	VehicleID     string    `json:"vehicle_id"`
	VehicleNumber string    `json:"vehicle_number"`
	GeofenceID    string    `json:"geofence_id"`
	GeofenceName  string    `json:"geofence_name"`
	EventType     string    `json:"event_type"`
	Latitude      float64   `json:"latitude"`
	Longitude     float64   `json:"longitude"`
	Timestamp     time.Time `json:"timestamp"`
}

type historyResponse struct {
	httpx.Meta
	Violations []Violation `json:"violations"`
	TotalCount int         `json:"total_count"`
}

type Handler struct{ pool *pgxpool.Pool }

func NewHandler(pool *pgxpool.Pool) *Handler { return &Handler{pool: pool} }

func parseTime(r *http.Request, name string) (*time.Time, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return nil, httpx.BadRequest(name + " must be an ISO 8601 timestamp, e.g. 2025-01-01T00:00:00Z")
	}
	return &t, nil
}

// History handles GET /violations/history.
func (h *Handler) History(r *http.Request) (int, httpx.Timed, error) {
	q := r.URL.Query()
	vehicleID, geofenceID := q.Get("vehicle_id"), q.Get("geofence_id")

	start, err := parseTime(r, "start_date")
	if err != nil {
		return 0, nil, err
	}
	end, err := parseTime(r, "end_date")
	if err != nil {
		return 0, nil, err
	}
	if start != nil && end != nil && start.After(*end) {
		return 0, nil, httpx.BadRequest("start_date must not be after end_date")
	}
	limit, offset, err := httpx.ParsePage(r, 50, 500)
	if err != nil {
		return 0, nil, err
	}
	ctx := r.Context()

	const where = `
		($1::text = '' OR v.vehicle_id = $1::text)
		AND ($2::text = '' OR v.geofence_id = $2::text)
		AND ($3::timestamptz IS NULL OR v.occurred_at >= $3::timestamptz)
		AND ($4::timestamptz IS NULL OR v.occurred_at <= $4::timestamptz)`

	var total int
	if err := h.pool.QueryRow(ctx, `SELECT count(*) FROM violations v WHERE`+where,
		vehicleID, geofenceID, start, end).Scan(&total); err != nil {
		return 0, nil, fmt.Errorf("count violations: %w", err)
	}

	rows, err := h.pool.Query(ctx, `
		SELECT v.id, v.vehicle_id, ve.vehicle_number, v.geofence_id, g.name,
		       v.event_type, v.latitude, v.longitude, v.occurred_at
		FROM violations v
		JOIN vehicles ve ON ve.id = v.vehicle_id
		JOIN geofences g ON g.id = v.geofence_id
		WHERE`+where+`
		ORDER BY v.occurred_at DESC, v.id DESC
		LIMIT $5 OFFSET $6`, vehicleID, geofenceID, start, end, limit, offset)
	if err != nil {
		return 0, nil, fmt.Errorf("query violations: %w", err)
	}
	defer rows.Close()

	out := make([]Violation, 0)
	for rows.Next() {
		var v Violation
		if err := rows.Scan(&v.ID, &v.VehicleID, &v.VehicleNumber, &v.GeofenceID, &v.GeofenceName,
			&v.EventType, &v.Latitude, &v.Longitude, &v.Timestamp); err != nil {
			return 0, nil, fmt.Errorf("scan violation: %w", err)
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return 0, nil, err
	}
	return http.StatusOK, &historyResponse{Violations: out, TotalCount: total}, nil
}
