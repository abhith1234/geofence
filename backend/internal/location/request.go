package location

import (
	"errors"
	"strings"
	"time"
)

// UpdateRequest is the POST /vehicles/location body. Coordinates are pointers
// so a missing field can be told apart from a legitimate 0.
type UpdateRequest struct {
	VehicleID string   `json:"vehicle_id"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
	Timestamp string   `json:"timestamp"`
}

// Update is a validated location update.
type Update struct {
	VehicleID string
	Lat, Lng  float64
	At        time.Time
}

// Parse validates the request and converts it to an Update.
func (r UpdateRequest) Parse() (Update, error) {
	id := strings.TrimSpace(r.VehicleID)
	switch {
	case id == "":
		return Update{}, errors.New("vehicle_id is required")
	case r.Latitude == nil:
		return Update{}, errors.New("latitude is required")
	case r.Longitude == nil:
		return Update{}, errors.New("longitude is required")
	case strings.TrimSpace(r.Timestamp) == "":
		return Update{}, errors.New("timestamp is required")
	}
	if *r.Latitude < -90 || *r.Latitude > 90 {
		return Update{}, errors.New("latitude must be between -90 and 90")
	}
	if *r.Longitude < -180 || *r.Longitude > 180 {
		return Update{}, errors.New("longitude must be between -180 and 180")
	}
	at, err := time.Parse(time.RFC3339, strings.TrimSpace(r.Timestamp))
	if err != nil {
		return Update{}, errors.New("timestamp must be ISO 8601, e.g. 2025-01-15T10:35:00Z")
	}
	return Update{VehicleID: id, Lat: *r.Latitude, Lng: *r.Longitude, At: at.UTC()}, nil
}
