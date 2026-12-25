package geofence

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"geofence/internal/id"
)

type Store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

// Create validates the geometry in PostGIS and inserts the geofence.
func (s *Store) Create(ctx context.Context, req CreateRequest) (Geofence, error) {
	wkt := ToWKT(req.Coordinates)

	var valid bool
	if err := s.pool.QueryRow(ctx,
		`SELECT ST_IsValid(ST_GeomFromText($1::text, 4326))`, wkt).Scan(&valid); err != nil {
		return Geofence{}, fmt.Errorf("check polygon validity: %w", err)
	}
	if !valid {
		return Geofence{}, ErrInvalidPolygon
	}

	g := Geofence{
		ID:          id.New(id.Geofence),
		Name:        req.Name,
		Description: req.Description,
		Coordinates: req.Coordinates,
		Category:    req.Category,
	}
	err := s.pool.QueryRow(ctx, `
		INSERT INTO geofences (id, name, description, category, boundary)
		VALUES ($1, $2, $3, $4, ST_GeomFromText($5::text, 4326))
		RETURNING created_at`,
		g.ID, g.Name, g.Description, g.Category, wkt).Scan(&g.CreatedAt)
	if err != nil {
		return Geofence{}, fmt.Errorf("insert geofence: %w", err)
	}
	return g, nil
}

// List returns one page of geofences (optionally filtered by category) and
// the total number of matches.
func (s *Store) List(ctx context.Context, category string, limit, offset int) ([]Geofence, int, error) {
	var total int
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM geofences WHERE ($1::text = '' OR category = $1::text)`,
		category).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count geofences: %w", err)
	}

	rows, err := s.pool.Query(ctx, `
		SELECT id, name, description, category, ST_AsGeoJSON(boundary), created_at
		FROM geofences
		WHERE ($1::text = '' OR category = $1::text)
		ORDER BY created_at DESC, id
		LIMIT $2 OFFSET $3`, category, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("query geofences: %w", err)
	}
	defer rows.Close()

	out := make([]Geofence, 0)
	for rows.Next() {
		var g Geofence
		var geoJSON string
		if err := rows.Scan(&g.ID, &g.Name, &g.Description, &g.Category, &geoJSON, &g.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan geofence: %w", err)
		}
		var parsed struct {
			Coordinates [][][]float64 `json:"coordinates"`
		}
		if err := json.Unmarshal([]byte(geoJSON), &parsed); err != nil || len(parsed.Coordinates) == 0 {
			return nil, 0, fmt.Errorf("parse boundary of %s: %v", g.ID, err)
		}
		g.Coordinates = FromGeoJSONRing(parsed.Coordinates[0])
		out = append(out, g)
	}
	return out, total, rows.Err()
}
