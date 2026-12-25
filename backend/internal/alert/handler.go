package alert

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"geofence/internal/httpx"
	"geofence/internal/id"
)

// RuleView is a rule joined with geofence and vehicle details for the API.
type RuleView struct {
	AlertID       string    `json:"alert_id"`
	GeofenceID    string    `json:"geofence_id"`
	GeofenceName  string    `json:"geofence_name"`
	VehicleID     *string   `json:"vehicle_id"`
	VehicleNumber *string   `json:"vehicle_number"`
	EventType     string    `json:"event_type"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

// ConfigureRequest is the POST /alerts/configure body.
type ConfigureRequest struct {
	GeofenceID string `json:"geofence_id"`
	VehicleID  string `json:"vehicle_id"`
	EventType  string `json:"event_type"`
}

type configureResponse struct {
	httpx.Meta
	AlertID    string  `json:"alert_id"`
	GeofenceID string  `json:"geofence_id"`
	VehicleID  *string `json:"vehicle_id"`
	EventType  string  `json:"event_type"`
	Status     string  `json:"status"`
}

type listResponse struct {
	httpx.Meta
	Alerts     []RuleView `json:"alerts"`
	TotalCount int        `json:"total_count"`
}

type Handler struct{ pool *pgxpool.Pool }

func NewHandler(pool *pgxpool.Pool) *Handler { return &Handler{pool: pool} }

// Configure handles POST /alerts/configure.
func (h *Handler) Configure(r *http.Request) (int, httpx.Timed, error) {
	var req ConfigureRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		return 0, nil, err
	}
	req.GeofenceID = strings.TrimSpace(req.GeofenceID)
	req.VehicleID = strings.TrimSpace(req.VehicleID)
	req.EventType = strings.TrimSpace(req.EventType)

	if req.GeofenceID == "" {
		return 0, nil, httpx.BadRequest("geofence_id is required")
	}
	switch req.EventType {
	case Entry, Exit, Both:
	case "":
		return 0, nil, httpx.BadRequest("event_type is required")
	default:
		return 0, nil, httpx.BadRequest("event_type must be one of: entry, exit, both")
	}

	ctx := r.Context()
	if ok, err := h.exists(ctx, "geofences", req.GeofenceID); err != nil {
		return 0, nil, err
	} else if !ok {
		return 0, nil, httpx.NotFound("geofence not found")
	}

	var vehicleID *string
	if req.VehicleID != "" {
		if ok, err := h.exists(ctx, "vehicles", req.VehicleID); err != nil {
			return 0, nil, err
		} else if !ok {
			return 0, nil, httpx.NotFound("vehicle not found")
		}
		vehicleID = &req.VehicleID
	}

	alertID := id.New(id.Alert)
	if _, err := h.pool.Exec(ctx, `
		INSERT INTO alert_rules (id, geofence_id, vehicle_id, event_type)
		VALUES ($1, $2, $3, $4)`, alertID, req.GeofenceID, vehicleID, req.EventType); err != nil {
		return 0, nil, fmt.Errorf("insert alert rule: %w", err)
	}
	return http.StatusCreated, &configureResponse{
		AlertID: alertID, GeofenceID: req.GeofenceID, VehicleID: vehicleID,
		EventType: req.EventType, Status: "active",
	}, nil
}

// exists checks that a row with the given id is present in table. The table
// name is always a package-internal literal, never user input.
func (h *Handler) exists(ctx context.Context, table, rowID string) (bool, error) {
	var ok bool
	err := h.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM "+table+" WHERE id = $1)", rowID).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("check %s exists: %w", table, err)
	}
	return ok, nil
}

// List handles GET /alerts?geofence_id=&vehicle_id=&limit=&offset=.
func (h *Handler) List(r *http.Request) (int, httpx.Timed, error) {
	q := r.URL.Query()
	geofenceID, vehicleID := q.Get("geofence_id"), q.Get("vehicle_id")
	limit, offset, err := httpx.ParsePage(r, 100, 500)
	if err != nil {
		return 0, nil, err
	}
	ctx := r.Context()

	var total int
	if err := h.pool.QueryRow(ctx, `
		SELECT count(*) FROM alert_rules r
		WHERE ($1::text = '' OR r.geofence_id = $1::text)
		  AND ($2::text = '' OR r.vehicle_id = $2::text)`,
		geofenceID, vehicleID).Scan(&total); err != nil {
		return 0, nil, fmt.Errorf("count alerts: %w", err)
	}

	rows, err := h.pool.Query(ctx, `
		SELECT r.id, r.geofence_id, g.name, r.vehicle_id, v.vehicle_number,
		       r.event_type, r.status, r.created_at
		FROM alert_rules r
		JOIN geofences g ON g.id = r.geofence_id
		LEFT JOIN vehicles v ON v.id = r.vehicle_id
		WHERE ($1::text = '' OR r.geofence_id = $1::text)
		  AND ($2::text = '' OR r.vehicle_id = $2::text)
		ORDER BY r.created_at DESC, r.id
		LIMIT $3 OFFSET $4`, geofenceID, vehicleID, limit, offset)
	if err != nil {
		return 0, nil, fmt.Errorf("query alerts: %w", err)
	}
	defer rows.Close()

	alerts := make([]RuleView, 0)
	for rows.Next() {
		var a RuleView
		if err := rows.Scan(&a.AlertID, &a.GeofenceID, &a.GeofenceName, &a.VehicleID,
			&a.VehicleNumber, &a.EventType, &a.Status, &a.CreatedAt); err != nil {
			return 0, nil, fmt.Errorf("scan alert: %w", err)
		}
		alerts = append(alerts, a)
	}
	if err := rows.Err(); err != nil {
		return 0, nil, err
	}
	return http.StatusOK, &listResponse{Alerts: alerts, TotalCount: total}, nil
}

