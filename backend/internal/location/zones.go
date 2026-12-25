// Package location handles vehicle location updates and entry/exit detection.
package location

import (
	"context"
	"fmt"
	"sort"

	"geofence/internal/db"
)

// Zone is a geofence containing (or recently containing) a vehicle.
type Zone struct {
	ID       string
	Name     string
	Category string
}

// DiffZones compares the zones a vehicle was inside (prev) with the zones it
// is inside now (cur) and returns the zones entered and exited, sorted.
func DiffZones(prev, cur []string) (entered, exited []string) {
	prevSet := make(map[string]struct{}, len(prev))
	for _, id := range prev {
		prevSet[id] = struct{}{}
	}
	curSet := make(map[string]struct{}, len(cur))
	for _, id := range cur {
		curSet[id] = struct{}{}
		if _, was := prevSet[id]; !was {
			entered = append(entered, id)
		}
	}
	for _, id := range prev {
		if _, is := curSet[id]; !is {
			exited = append(exited, id)
		}
	}
	sort.Strings(entered)
	sort.Strings(exited)
	return entered, exited
}

// zonesContaining returns geofences whose boundary covers the point (points
// exactly on the boundary count as inside). The GiST index on boundary makes
// this an index scan. PostGIS expects (longitude, latitude).
func zonesContaining(ctx context.Context, q db.Querier, lat, lng float64) ([]Zone, error) {
	rows, err := q.Query(ctx, `
		SELECT id, name, category
		FROM geofences
		WHERE ST_Covers(boundary, ST_SetSRID(ST_MakePoint($1, $2), 4326))
		ORDER BY id`, lng, lat)
	if err != nil {
		return nil, fmt.Errorf("query containing zones: %w", err)
	}
	defer rows.Close()
	zones := make([]Zone, 0)
	for rows.Next() {
		var z Zone
		if err := rows.Scan(&z.ID, &z.Name, &z.Category); err != nil {
			return nil, fmt.Errorf("scan zone: %w", err)
		}
		zones = append(zones, z)
	}
	return zones, rows.Err()
}

func zonesByID(ctx context.Context, q db.Querier, ids []string) (map[string]Zone, error) {
	out := make(map[string]Zone, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := q.Query(ctx, `SELECT id, name, category FROM geofences WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, fmt.Errorf("query zones by id: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var z Zone
		if err := rows.Scan(&z.ID, &z.Name, &z.Category); err != nil {
			return nil, fmt.Errorf("scan zone: %w", err)
		}
		out[z.ID] = z
	}
	return out, rows.Err()
}

func ids(zones []Zone) []string {
	out := make([]string, len(zones))
	for i, z := range zones {
		out[i] = z.ID
	}
	return out
}
