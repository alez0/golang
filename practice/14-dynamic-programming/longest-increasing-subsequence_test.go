package dp

import (
	"reflect"
	"testing"
)

func TestLengthOfLIS(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{"classic", []int{10, 9, 2, 5, 3, 7, 101, 18}, 4},
		{"with zeros", []int{0, 1, 0, 3, 2, 3}, 4},
		{"all equal", []int{7, 7, 7}, 1},
		{"strictly decreasing", []int{5, 4, 3, 2, 1}, 1},
		{"empty", []int{}, 0},
		{"single", []int{1}, 1},
		{"already increasing", []int{1, 2, 3, 4, 5}, 5},
		{"plateau then step", []int{2, 2, 2, 3}, 2},
		{"negatives", []int{-3, -2, -5, -1, -4}, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := append([]int{}, tt.nums...)
			got := LengthOfLIS(tt.nums)
			if got != tt.want {
				t.Errorf("LengthOfLIS(%v) = %d, want %d", tt.nums, got, tt.want)
			}
			if !reflect.DeepEqual(tt.nums, original) {
				t.Errorf("LengthOfLIS mutated its input: %v -> %v", original, tt.nums)
			}
		})
	}
}
