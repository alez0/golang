package heaps

import (
	"reflect"
	"testing"
)

func TestKthLargest(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		k    int
		want int
	}{
		{"classic", []int{3, 2, 1, 5, 6, 4}, 2, 5},
		{"with duplicates", []int{3, 2, 3, 1, 2, 4, 5, 5, 6}, 4, 4},
		{"single", []int{1}, 1, 1},
		{"k equals length", []int{2, 1}, 2, 1},
		{"k is one", []int{2, 1}, 1, 2},
		{"all duplicates", []int{7, 7, 7}, 2, 7},
		{"negatives", []int{-1, -2, -3}, 1, -1},
		{"descending", []int{5, 4, 3, 2, 1}, 5, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := append([]int{}, tt.nums...)
			got := KthLargest(tt.nums, tt.k)
			if got != tt.want {
				t.Errorf("KthLargest(%v, %d) = %d, want %d", tt.nums, tt.k, got, tt.want)
			}
			if !reflect.DeepEqual(tt.nums, original) {
				t.Errorf("KthLargest mutated its input: %v -> %v", original, tt.nums)
			}
		})
	}
}
