package location

import "testing"

func f(v float64) *float64 { return &v }

func TestParse(t *testing.T) {
	good := UpdateRequest{VehicleID: "veh_1", Latitude: f(0), Longitude: f(0), Timestamp: "2025-01-15T10:35:00Z"}
	u, err := good.Parse()
	if err != nil {
		t.Fatalf("zero coordinates must be valid: %v", err)
	}
	if u.At.Year() != 2025 {
		t.Fatalf("bad timestamp parse: %v", u.At)
	}

	bad := map[string]UpdateRequest{
		"no vehicle":    {Latitude: f(1), Longitude: f(1), Timestamp: "2025-01-15T10:35:00Z"},
		"no latitude":   {VehicleID: "v", Longitude: f(1), Timestamp: "2025-01-15T10:35:00Z"},
		"no longitude":  {VehicleID: "v", Latitude: f(1), Timestamp: "2025-01-15T10:35:00Z"},
		"no timestamp":  {VehicleID: "v", Latitude: f(1), Longitude: f(1)},
		"lat too big":   {VehicleID: "v", Latitude: f(90.1), Longitude: f(1), Timestamp: "2025-01-15T10:35:00Z"},
		"lng too small": {VehicleID: "v", Latitude: f(1), Longitude: f(-180.1), Timestamp: "2025-01-15T10:35:00Z"},
		"bad timestamp": {VehicleID: "v", Latitude: f(1), Longitude: f(1), Timestamp: "yesterday"},
	}
	for name, req := range bad {
		if _, err := req.Parse(); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}
