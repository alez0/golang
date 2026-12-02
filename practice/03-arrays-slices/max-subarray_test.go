package arrs

import "testing"

func TestMaxSubarray(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{"classic mixed", []int{-2, 1, -3, 4, -1, 2, 1, -5, 4}, 6},
		{"single positive", []int{1}, 1},
		{"single negative", []int{-1}, -1},
		{"all negative", []int{-2, -3, -1}, -1},
		{"drop negative suffix", []int{5, -2, 3}, 6},
		{"all positive", []int{1, 2, 3}, 6},
		{"negative then positive", []int{-2, 1}, 1},
		{"empty", []int{}, 0},
		{"large values", []int{1000000000, 1000000000, -1}, 2000000000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MaxSubarray(tt.nums); got != tt.want {
				t.Errorf("MaxSubarray(%v) = %d, want %d", tt.nums, got, tt.want)
			}
		})
	}
}
