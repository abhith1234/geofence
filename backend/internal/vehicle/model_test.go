package vehicle

import "testing"

func TestValidate(t *testing.T) {
	good := CreateRequest{VehicleNumber: " KA-01 ", DriverName: "A", VehicleType: "truck", Phone: "1"}
	if err := good.Validate(); err != nil {
		t.Fatalf("valid request rejected: %v", err)
	}
	if good.VehicleNumber != "KA-01" {
		t.Fatalf("not trimmed: %q", good.VehicleNumber)
	}
	cases := map[string]CreateRequest{
		"vehicle_number": {DriverName: "A", VehicleType: "t", Phone: "1"},
		"driver_name":    {VehicleNumber: "X", VehicleType: "t", Phone: "1"},
		"vehicle_type":   {VehicleNumber: "X", DriverName: "A", Phone: "1"},
		"phone":          {VehicleNumber: "X", DriverName: "A", VehicleType: "t", Phone: "  "},
	}
	for field, req := range cases {
		if err := req.Validate(); err == nil {
			t.Errorf("missing %s should fail", field)
		}
	}
}
