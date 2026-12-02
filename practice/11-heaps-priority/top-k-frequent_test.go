package heaps

import (
	"reflect"
	"testing"
)

func TestTopKFrequent(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		k    int
		want []int
	}{
		{"classic", []int{1, 1, 1, 2, 2, 3}, 2, []int{1, 2}},
		{"single", []int{1}, 1, []int{1}},
		{"tie broken by value", []int{4, 4, 5, 5, 6}, 2, []int{4, 5}},
		{"all once", []int{1, 2, 3}, 3, []int{1, 2, 3}},
		{"negatives tie", []int{-1, -1, 2, 2, 3}, 2, []int{-1, 2}},
		{"k is one", []int{1, 1, 2, 2}, 1, []int{1}},
		{"clear winner", []int{5, 5, 5, 1, 1, 2}, 1, []int{5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := append([]int{}, tt.nums...)
			got := TopKFrequent(tt.nums, tt.k)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("TopKFrequent(%v, %d) = %v, want %v", tt.nums, tt.k, got, tt.want)
			}
			if !reflect.DeepEqual(tt.nums, original) {
				t.Errorf("TopKFrequent mutated its input: %v -> %v", original, tt.nums)
			}
		})
	}
}
