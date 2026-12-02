package recursion

import (
	"reflect"
	"testing"
)

func TestPermutations(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want [][]int
	}{
		{
			name: "three elements",
			nums: []int{1, 2, 3},
			want: [][]int{
				{1, 2, 3}, {1, 3, 2},
				{2, 1, 3}, {2, 3, 1},
				{3, 1, 2}, {3, 2, 1},
			},
		},
		{
			name: "single",
			nums: []int{1},
			want: [][]int{{1}},
		},
		{
			name: "empty",
			nums: []int{},
			want: [][]int{{}},
		},
		{
			name: "two elements",
			nums: []int{0, 1},
			want: [][]int{{0, 1}, {1, 0}},
		},
		{
			name: "unsorted input",
			nums: []int{3, 1, 2},
			want: [][]int{
				{1, 2, 3}, {1, 3, 2},
				{2, 1, 3}, {2, 3, 1},
				{3, 1, 2}, {3, 2, 1},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := append([]int{}, tt.nums...)
			got := Permutations(tt.nums)
			if !equalMatrix(got, tt.want) {
				t.Errorf("Permutations(%v) = %v, want %v", tt.nums, got, tt.want)
			}
			if !reflect.DeepEqual(tt.nums, original) {
				t.Errorf("Permutations mutated its input: %v -> %v", original, tt.nums)
			}
		})
	}
}

func TestPermutationsCount(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5, 6, 7}
	got := Permutations(nums)
	if want := 5040; len(got) != want {
		t.Fatalf("Permutations(1..7) returned %d permutations, want %d", len(got), want)
	}
	for i, p := range got {
		if len(p) != len(nums) {
			t.Fatalf("permutation %d has length %d, want %d", i, len(p), len(nums))
		}
	}
}
