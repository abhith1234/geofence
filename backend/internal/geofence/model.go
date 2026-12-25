// Package geofence implements geofence creation and listing.
package geofence

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Allowed geofence categories.
const (
	DeliveryZone   = "delivery_zone"
	RestrictedZone = "restricted_zone"
	TollZone       = "toll_zone"
	CustomerArea   = "customer_area"
)

var validCategories = map[string]bool{
	DeliveryZone: true, RestrictedZone: true, TollZone: true, CustomerArea: true,
}

// Geofence is the API representation. Coordinates are [latitude, longitude].
type Geofence struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Coordinates [][]float64 `json:"coordinates"`
	Category    string      `json:"category"`
	CreatedAt   time.Time   `json:"created_at"`
}

// CreateRequest is the POST /geofences body.
type CreateRequest struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Coordinates [][]float64 `json:"coordinates"`
	Category    string      `json:"category"`
}

// ErrInvalidPolygon is returned when PostGIS deems the geometry invalid
// (for example a self-intersecting boundary).
var ErrInvalidPolygon = errors.New("coordinates do not form a valid polygon (boundary must not cross itself)")

// Validate checks the request against the documented rules and normalises
// string fields in place.
func (r *CreateRequest) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Description = strings.TrimSpace(r.Description)
	r.Category = strings.TrimSpace(r.Category)

	if r.Name == "" {
		return errors.New("name is required")
	}
	if r.Category == "" {
		return errors.New("category is required")
	}
	if !validCategories[r.Category] {
		return fmt.Errorf("category must be one of: %s, %s, %s, %s",
			DeliveryZone, RestrictedZone, TollZone, CustomerArea)
	}
	return ValidateCoordinates(r.Coordinates)
}

// ValidateCoordinates enforces: [lat, lng] pairs in range, closed ring,
// at least 4 points and at least 3 distinct vertices.
func ValidateCoordinates(coords [][]float64) error {
	if len(coords) == 0 {
		return errors.New("coordinates are required")
	}
	if len(coords) < 4 {
		return errors.New("coordinates must contain at least 4 points (3 unique points plus the closing point)")
	}
	distinct := make(map[[2]float64]struct{}, len(coords))
	for i, p := range coords {
		if len(p) != 2 {
			return fmt.Errorf("coordinates[%d] must be a [latitude, longitude] pair", i)
		}
		lat, lng := p[0], p[1]
		if lat < -90 || lat > 90 {
			return fmt.Errorf("coordinates[%d]: latitude %v is out of range (-90 to 90)", i, lat)
		}
		if lng < -180 || lng > 180 {
			return fmt.Errorf("coordinates[%d]: longitude %v is out of range (-180 to 180)", i, lng)
		}
		distinct[[2]float64{lat, lng}] = struct{}{}
	}
	first, last := coords[0], coords[len(coords)-1]
	if first[0] != last[0] || first[1] != last[1] {
		return errors.New("polygon must be closed: the first and last coordinates must be identical")
	}
	if len(distinct) < 3 {
		return errors.New("polygon needs at least 3 distinct points")
	}
	return nil
}

// ToWKT converts [lat, lng] pairs into a PostGIS polygon in WKT, which is
// ordered (longitude latitude). This is the only place the axis swap happens
// on the way in; see FromGeoJSONRing for the way out.
func ToWKT(coords [][]float64) string {
	var b strings.Builder
	b.WriteString("POLYGON((")
	for i, p := range coords {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(strconv.FormatFloat(p[1], 'f', -1, 64))
		b.WriteByte(' ')
		b.WriteString(strconv.FormatFloat(p[0], 'f', -1, 64))
	}
	b.WriteString("))")
	return b.String()
}

// FromGeoJSONRing converts a GeoJSON ring ([lng, lat]) to API [lat, lng] pairs.
func FromGeoJSONRing(ring [][]float64) [][]float64 {
	out := make([][]float64, 0, len(ring))
	for _, p := range ring {
		if len(p) < 2 {
			continue
		}
		out = append(out, []float64{p[1], p[0]})
	}
	return out
}
