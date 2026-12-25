// Package alert implements alert rules and the real-time notification payload.
package alert

import (
	"context"
	"fmt"
	"time"

	"geofence/internal/db"
)

// Event types.
const (
	Entry = "entry"
	Exit  = "exit"
	Both  = "both"
)

// Rule is a configured alert rule. A nil VehicleID applies to all vehicles.
type Rule struct {
	ID         string
	GeofenceID string
	VehicleID  *string
	EventType  string // entry, exit or both
}

// Matches reports whether the rule fires for a vehicle's entry/exit event.
func (r Rule) Matches(vehicleID, geofenceID, eventType string) bool {
	if r.GeofenceID != geofenceID {
		return false
	}
	if r.VehicleID != nil && *r.VehicleID != vehicleID {
		return false
	}
	return r.EventType == Both || r.EventType == eventType
}

// FirstMatch returns the first rule matching the event. Using only one match
// per event avoids sending duplicate alerts when several rules overlap.
func FirstMatch(rules []Rule, vehicleID, geofenceID, eventType string) (Rule, bool) {
	for _, r := range rules {
		if r.Matches(vehicleID, geofenceID, eventType) {
			return r, true
		}
	}
	return Rule{}, false
}

// LoadActiveRules fetches active rules for the given geofences that apply to
// the vehicle (vehicle-specific or all-vehicles).
func LoadActiveRules(ctx context.Context, q db.Querier, geofenceIDs []string, vehicleID string) ([]Rule, error) {
	if len(geofenceIDs) == 0 {
		return nil, nil
	}
	rows, err := q.Query(ctx, `
		SELECT id, geofence_id, vehicle_id, event_type
		FROM alert_rules
		WHERE status = 'active'
		  AND geofence_id = ANY($1)
		  AND (vehicle_id IS NULL OR vehicle_id = $2)
		ORDER BY created_at, id`, geofenceIDs, vehicleID)
	if err != nil {
		return nil, fmt.Errorf("query alert rules: %w", err)
	}
	defer rows.Close()
	var rules []Rule
	for rows.Next() {
		var r Rule
		if err := rows.Scan(&r.ID, &r.GeofenceID, &r.VehicleID, &r.EventType); err != nil {
			return nil, fmt.Errorf("scan alert rule: %w", err)
		}
		rules = append(rules, r)
	}
	return rules, rows.Err()
}

// Notification is the message pushed over the WebSocket.
type Notification struct {
	EventID   string       `json:"event_id"`
	EventType string       `json:"event_type"`
	Timestamp time.Time    `json:"timestamp"`
	Vehicle   VehicleInfo  `json:"vehicle"`
	Geofence  GeofenceInfo `json:"geofence"`
	Location  LocationInfo `json:"location"`
}

type VehicleInfo struct {
	VehicleID     string `json:"vehicle_id"`
	VehicleNumber string `json:"vehicle_number"`
	DriverName    string `json:"driver_name"`
}

type GeofenceInfo struct {
	GeofenceID   string `json:"geofence_id"`
	GeofenceName string `json:"geofence_name"`
	Category     string `json:"category"`
}

type LocationInfo struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}
