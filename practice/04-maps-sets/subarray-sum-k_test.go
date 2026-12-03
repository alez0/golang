package mapset

import "testing"

func TestSubarraySum(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		k    int
		want int
	}{
		{"three ones", []int{1, 1, 1}, 2, 2},
		{"increasing", []int{1, 2, 3}, 3, 2},
		{"with negative", []int{1, -1, 0}, 0, 3},
		{"single negative pair", []int{-1, -1, 1}, 0, 1},
		{"leetcode sample", []int{3, 4, 7, 2, -3, 1, 4, 2}, 7, 4},
		{"all zeros", []int{0, 0, 0}, 0, 6},
		{"empty", []int{}, 5, 0},
		{"single match", []int{1}, 1, 1},
		{"single miss", []int{1}, 0, 0},
		{"no subarray", []int{5, 6, 7}, 100, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SubarraySum(tt.nums, tt.k); got != tt.want {
				t.Errorf("SubarraySum(%v, %d) = %d, want %d", tt.nums, tt.k, got, tt.want)
			}
		})
	}
}
