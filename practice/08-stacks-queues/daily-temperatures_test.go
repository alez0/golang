package stacks

import (
	"reflect"
	"testing"
)

func TestDailyTemperatures(t *testing.T) {
	tests := []struct {
		name string
		t    []int
		want []int
	}{
		{"classic", []int{73, 74, 75, 71, 69, 72, 76, 73}, []int{1, 1, 4, 2, 1, 1, 0, 0}},
		{"increasing", []int{30, 40, 50, 60}, []int{1, 1, 1, 0}},
		{"three increasing", []int{30, 60, 90}, []int{1, 1, 0}},
		{"decreasing", []int{90, 80, 70}, []int{0, 0, 0}},
		{"single", []int{55}, []int{0}},
		{"empty", []int{}, []int{}},
		{"equal values", []int{70, 70, 70}, []int{0, 0, 0}},
		{"mixed", []int{70, 71, 70, 72}, []int{1, 2, 1, 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DailyTemperatures(tt.t)
			if len(got) != len(tt.want) {
				t.Fatalf("DailyTemperatures(%v) returned %d values, want %d: %v", tt.t, len(got), len(tt.want), got)
			}
			if len(tt.want) > 0 && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("DailyTemperatures(%v) = %v, want %v", tt.t, got, tt.want)
			}
		})
	}
}
