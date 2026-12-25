package location

import (
	"reflect"
	"testing"
)

func TestDiffZones(t *testing.T) {
	tests := []struct {
		name        string
		prev, cur   []string
		entered     []string
		exited      []string
	}{
		{"first update inside one zone", nil, []string{"g1"}, []string{"g1"}, nil},
		{"stays inside", []string{"g1"}, []string{"g1"}, nil, nil},
		{"leaves zone", []string{"g1"}, nil, nil, []string{"g1"}},
		{"jumps between zones", []string{"g1"}, []string{"g2"}, []string{"g2"}, []string{"g1"}},
		{"overlapping: enters second", []string{"g1"}, []string{"g1", "g2"}, []string{"g2"}, nil},
		{"outside to outside", nil, nil, nil, nil},
		{"sorted output", nil, []string{"g3", "g1", "g2"}, []string{"g1", "g2", "g3"}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			entered, exited := DiffZones(tc.prev, tc.cur)
			if !reflect.DeepEqual(entered, tc.entered) {
				t.Errorf("entered = %v, want %v", entered, tc.entered)
			}
			if !reflect.DeepEqual(exited, tc.exited) {
				t.Errorf("exited = %v, want %v", exited, tc.exited)
			}
		})
	}
}
