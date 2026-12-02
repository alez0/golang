package bits

import (
	"reflect"
	"testing"
)

func TestCountBits(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want []int
	}{
		{"negative", -1, []int{}},
		{"zero", 0, []int{0}},
		{"one", 1, []int{0, 1}},
		{"two", 2, []int{0, 1, 1}},
		{"five", 5, []int{0, 1, 1, 2, 1, 2}},
		{"eight", 8, []int{0, 1, 1, 2, 1, 2, 2, 3, 1}},
		{"fifteen", 15, []int{
			0, 1, 1, 2, 1, 2, 2, 3,
			1, 2, 2, 3, 2, 3, 3, 4,
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CountBits(tt.n)
			if len(got) != len(tt.want) {
				t.Fatalf("CountBits(%d) returned %d values, want %d: %v", tt.n, len(got), len(tt.want), got)
			}
			if len(tt.want) > 0 && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("CountBits(%d) = %v, want %v", tt.n, got, tt.want)
			}
		})
	}
}
