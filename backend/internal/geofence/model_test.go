package geofence

import (
	"strings"
	"testing"
)

var square = [][]float64{
	{37.7749, -122.4194}, {37.7849, -122.4194}, {37.7849, -122.4094},
	{37.7749, -122.4094}, {37.7749, -122.4194},
}

func TestValidateCoordinates(t *testing.T) {
	tests := []struct {
		name    string
		coords  [][]float64
		wantErr string // substring; empty means valid
	}{
		{"valid square", square, ""},
		{"empty", nil, "required"},
		{"too few points", square[:3], "at least 4"},
		{"not closed", [][]float64{{0, 0}, {0, 1}, {1, 1}, {1, 0}}, "closed"},
		{"latitude out of range", [][]float64{{91, 0}, {0, 1}, {1, 1}, {91, 0}}, "latitude"},
		{"longitude out of range", [][]float64{{0, 181}, {0, 1}, {1, 1}, {0, 181}}, "longitude"},
		{"bad pair length", [][]float64{{0, 0}, {0, 1, 5}, {1, 1}, {0, 0}}, "pair"},
		{"degenerate (2 distinct points)", [][]float64{{0, 0}, {1, 1}, {1, 1}, {0, 0}}, "distinct"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateCoordinates(tc.coords)
			switch {
			case tc.wantErr == "" && err != nil:
				t.Fatalf("unexpected error: %v", err)
			case tc.wantErr != "" && err == nil:
				t.Fatalf("expected error containing %q", tc.wantErr)
			case tc.wantErr != "" && !strings.Contains(err.Error(), tc.wantErr):
				t.Fatalf("error %q does not contain %q", err, tc.wantErr)
			}
		})
	}
}

func TestCreateRequestValidate(t *testing.T) {
	ok := CreateRequest{Name: "  Zone ", Coordinates: square, Category: RestrictedZone}
	if err := ok.Validate(); err != nil {
		t.Fatalf("valid request rejected: %v", err)
	}
	if ok.Name != "Zone" {
		t.Fatalf("name not trimmed: %q", ok.Name)
	}
	for name, req := range map[string]CreateRequest{
		"missing name":     {Coordinates: square, Category: TollZone},
		"missing category": {Name: "x", Coordinates: square},
		"bad category":     {Name: "x", Coordinates: square, Category: "nope"},
	} {
		if err := req.Validate(); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestToWKTSwapsAxes(t *testing.T) {
	got := ToWKT([][]float64{{37.5, -122.25}, {38, -122}, {37, -121}, {37.5, -122.25}})
	want := "POLYGON((-122.25 37.5, -122 38, -121 37, -122.25 37.5))"
	if got != want {
		t.Fatalf("ToWKT = %q, want %q", got, want)
	}
}

func TestFromGeoJSONRingSwapsAxes(t *testing.T) {
	got := FromGeoJSONRing([][]float64{{-122.25, 37.5}, {-122, 38}})
	if got[0][0] != 37.5 || got[0][1] != -122.25 || got[1][0] != 38 || got[1][1] != -122 {
		t.Fatalf("unexpected ring: %v", got)
	}
}
