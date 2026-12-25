package alert

import "testing"

func strp(s string) *string { return &s }

func TestRuleMatches(t *testing.T) {
	tests := []struct {
		name string
		rule Rule
		veh  string
		geo  string
		evt  string
		want bool
	}{
		{"entry rule, entry event", Rule{GeofenceID: "g1", EventType: Entry}, "v1", "g1", Entry, true},
		{"entry rule, exit event", Rule{GeofenceID: "g1", EventType: Entry}, "v1", "g1", Exit, false},
		{"exit rule, exit event", Rule{GeofenceID: "g1", EventType: Exit}, "v1", "g1", Exit, true},
		{"both rule, entry", Rule{GeofenceID: "g1", EventType: Both}, "v1", "g1", Entry, true},
		{"both rule, exit", Rule{GeofenceID: "g1", EventType: Both}, "v1", "g1", Exit, true},
		{"other geofence", Rule{GeofenceID: "g2", EventType: Both}, "v1", "g1", Entry, false},
		{"vehicle-specific match", Rule{GeofenceID: "g1", VehicleID: strp("v1"), EventType: Both}, "v1", "g1", Entry, true},
		{"vehicle-specific other vehicle", Rule{GeofenceID: "g1", VehicleID: strp("v2"), EventType: Both}, "v1", "g1", Entry, false},
		{"all-vehicles rule", Rule{GeofenceID: "g1", VehicleID: nil, EventType: Entry}, "anyone", "g1", Entry, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.rule.Matches(tc.veh, tc.geo, tc.evt); got != tc.want {
				t.Fatalf("Matches = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestFirstMatchReturnsSingleRule(t *testing.T) {
	rules := []Rule{
		{ID: "a", GeofenceID: "g1", EventType: Exit},
		{ID: "b", GeofenceID: "g1", EventType: Entry},
		{ID: "c", GeofenceID: "g1", EventType: Both},
	}
	r, ok := FirstMatch(rules, "v1", "g1", Entry)
	if !ok || r.ID != "b" {
		t.Fatalf("got %+v ok=%v, want rule b", r, ok)
	}
	if _, ok := FirstMatch(rules, "v1", "g9", Entry); ok {
		t.Fatal("no rule should match unknown geofence")
	}
}
