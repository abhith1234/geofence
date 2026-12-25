package location

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"geofence/internal/alert"
	"geofence/internal/httpx"
	"geofence/internal/id"
)

// Publisher delivers a serialized alert to connected clients. Implementations
// must not block (the WebSocket hub drops slow clients instead).
type Publisher interface{ Publish(msg []byte) }

type Service struct {
	pool *pgxpool.Pool
	pub  Publisher
}

func NewService(pool *pgxpool.Pool, pub Publisher) *Service {
	return &Service{pool: pool, pub: pub}
}

type transition struct {
	geofenceID string
	eventType  string
}

// Apply stores a location update, detects entry/exit events, records them,
// persists matching alerts, and returns the zones the vehicle is now inside.
// Everything is one transaction; the vehicle row is locked so concurrent
// updates for the same vehicle are processed in order. Alerts are published
// to WebSocket clients only after the commit.
func (s *Service) Apply(ctx context.Context, u Update) ([]Zone, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() // no-op after Commit

	var vehicleNumber, driverName string
	err = tx.QueryRow(ctx,
		`SELECT vehicle_number, driver_name FROM vehicles WHERE id = $1 FOR UPDATE`,
		u.VehicleID).Scan(&vehicleNumber, &driverName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, httpx.NotFound("vehicle not found")
	}
	if err != nil {
		return nil, fmt.Errorf("lock vehicle: %w", err)
	}

	var latest *time.Time
	if err := tx.QueryRow(ctx,
		`SELECT max(recorded_at) FROM vehicle_locations WHERE vehicle_id = $1`,
		u.VehicleID).Scan(&latest); err != nil {
		return nil, fmt.Errorf("read latest location: %w", err)
	}
	// A late-arriving, older fix is kept in history but must not flip state.
	stale := latest != nil && u.At.Before(*latest)

	if _, err := tx.Exec(ctx, `
		INSERT INTO vehicle_locations (vehicle_id, location, recorded_at)
		VALUES ($1, ST_SetSRID(ST_MakePoint($2, $3), 4326), $4)`,
		u.VehicleID, u.Lng, u.Lat, u.At); err != nil {
		return nil, fmt.Errorf("insert location: %w", err)
	}

	current, err := zonesContaining(ctx, tx, u.Lat, u.Lng)
	if err != nil {
		return nil, err
	}

	var payloads [][]byte
	if !stale {
		payloads, err = s.recordTransitions(ctx, tx, u, vehicleNumber, driverName, current)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}
	for _, p := range payloads {
		s.pub.Publish(p)
	}
	return current, nil
}

func (s *Service) recordTransitions(ctx context.Context, tx pgx.Tx, u Update,
	vehicleNumber, driverName string, current []Zone) ([][]byte, error) {

	rows, err := tx.Query(ctx,
		`SELECT geofence_id FROM vehicle_geofence_state WHERE vehicle_id = $1`, u.VehicleID)
	if err != nil {
		return nil, fmt.Errorf("read zone state: %w", err)
	}
	var prev []string
	for rows.Next() {
		var gid string
		if err := rows.Scan(&gid); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan zone state: %w", err)
		}
		prev = append(prev, gid)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	entered, exited := DiffZones(prev, ids(current))
	if len(entered) == 0 && len(exited) == 0 {
		return nil, nil
	}

	// Exits are recorded before entries so a jump between zones reads naturally.
	var transitions []transition
	for _, g := range exited {
		transitions = append(transitions, transition{g, alert.Exit})
	}
	for _, g := range entered {
		transitions = append(transitions, transition{g, alert.Entry})
	}

	involved := append(append([]string{}, exited...), entered...)
	zones, err := zonesByID(ctx, tx, involved)
	if err != nil {
		return nil, err
	}
	rules, err := alert.LoadActiveRules(ctx, tx, involved, u.VehicleID)
	if err != nil {
		return nil, err
	}

	var payloads [][]byte
	for _, t := range transitions {
		if t.eventType == alert.Entry {
			_, err = tx.Exec(ctx, `
				INSERT INTO vehicle_geofence_state (vehicle_id, geofence_id, since)
				VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, u.VehicleID, t.geofenceID, u.At)
		} else {
			_, err = tx.Exec(ctx,
				`DELETE FROM vehicle_geofence_state WHERE vehicle_id = $1 AND geofence_id = $2`,
				u.VehicleID, t.geofenceID)
		}
		if err != nil {
			return nil, fmt.Errorf("update zone state: %w", err)
		}

		violationID := id.New(id.Violation)
		if _, err := tx.Exec(ctx, `
			INSERT INTO violations (id, vehicle_id, geofence_id, event_type, latitude, longitude, occurred_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			violationID, u.VehicleID, t.geofenceID, t.eventType, u.Lat, u.Lng, u.At); err != nil {
			return nil, fmt.Errorf("insert violation: %w", err)
		}

		rule, matched := alert.FirstMatch(rules, u.VehicleID, t.geofenceID, t.eventType)
		if !matched {
			continue
		}
		zone := zones[t.geofenceID]
		n := alert.Notification{
			EventID:   id.New(id.Event),
			EventType: t.eventType,
			Timestamp: u.At,
			Vehicle:   alert.VehicleInfo{VehicleID: u.VehicleID, VehicleNumber: vehicleNumber, DriverName: driverName},
			Geofence:  alert.GeofenceInfo{GeofenceID: zone.ID, GeofenceName: zone.Name, Category: zone.Category},
			Location:  alert.LocationInfo{Latitude: u.Lat, Longitude: u.Lng},
		}
		payload, err := json.Marshal(n)
		if err != nil {
			return nil, fmt.Errorf("marshal notification: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO alert_events (id, violation_id, rule_id, payload)
			VALUES ($1, $2, $3, $4)`, n.EventID, violationID, rule.ID, payload); err != nil {
			return nil, fmt.Errorf("insert alert event: %w", err)
		}
		payloads = append(payloads, payload)
	}
	slog.Info("geofence events", "vehicle", u.VehicleID, "entered", entered, "exited", exited, "alerts", len(payloads))
	return payloads, nil
}

// Status is a vehicle's latest known position and the zones containing it.
type Status struct {
	VehicleNumber string
	Latest        *Fix // nil if no location has been recorded yet
	Zones         []Zone
}

type Fix struct {
	Latitude  float64
	Longitude float64
	Timestamp time.Time
}

// Current returns the latest location of a vehicle and the geofences that
// contain it right now (recomputed, so newly created geofences are included).
func (s *Service) Current(ctx context.Context, vehicleID string) (Status, error) {
	var st Status
	var lat, lng *float64
	var at *time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT v.vehicle_number, ST_Y(l.location), ST_X(l.location), l.recorded_at
		FROM vehicles v
		LEFT JOIN LATERAL (
			SELECT location, recorded_at FROM vehicle_locations
			WHERE vehicle_id = v.id
			ORDER BY recorded_at DESC, id DESC LIMIT 1
		) l ON true
		WHERE v.id = $1`, vehicleID).Scan(&st.VehicleNumber, &lat, &lng, &at)
	if errors.Is(err, pgx.ErrNoRows) {
		return Status{}, httpx.NotFound("vehicle not found")
	}
	if err != nil {
		return Status{}, fmt.Errorf("query current location: %w", err)
	}
	st.Zones = []Zone{}
	if lat == nil || lng == nil || at == nil {
		return st, nil
	}
	st.Latest = &Fix{Latitude: *lat, Longitude: *lng, Timestamp: *at}
	st.Zones, err = zonesContaining(ctx, s.pool, *lat, *lng)
	return st, err
}
