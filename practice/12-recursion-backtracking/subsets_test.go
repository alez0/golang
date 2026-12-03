package recursion

import "testing"

// equalMatrix compares two slices of int slices, treating nil and empty
// inner slices as equal. Backtracking answers may legitimately use either.
func equalMatrix(a, b [][]int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if len(a[i]) != len(b[i]) {
			return false
		}
		for j := range a[i] {
			if a[i][j] != b[i][j] {
				return false
			}
		}
	}
	return true
}

func TestSubsets(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want [][]int
	}{
		{
			name: "three elements",
			nums: []int{1, 2, 3},
			want: [][]int{
				{}, {1}, {1, 2}, {1, 2, 3}, {1, 3}, {2}, {2, 3}, {3},
			},
		},
		{
			name: "single",
			nums: []int{0},
			want: [][]int{{}, {0}},
		},
		{
			name: "empty input",
			nums: []int{},
			want: [][]int{{}},
		},
		{
			name: "two elements",
			nums: []int{4, 5},
			want: [][]int{{}, {4}, {4, 5}, {5}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Subsets(tt.nums)
			if !equalMatrix(got, tt.want) {
				t.Errorf("Subsets(%v) = %v, want %v", tt.nums, got, tt.want)
			}
		})
	}
}

func TestSubsetsCount(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	got := Subsets(nums)
	if want := 1 << len(nums); len(got) != want {
		t.Fatalf("Subsets(1..10) returned %d subsets, want %d", len(got), want)
	}
	for i, sub := range got {
		if len(sub) > len(nums) {
			t.Fatalf("subset %d has length %d, longer than the input", i, len(sub))
		}
	}
}

// Subsets must not return aliased slices: mutating one result must not
// change another.
func TestSubsetsAreIndependent(t *testing.T) {
	got := Subsets([]int{1, 2})
	if len(got) != 4 {
		t.Fatalf("got %d subsets, want 4", len(got))
	}
	if len(got[3]) != 1 {
		t.Fatalf("subset 3 = %v, want length 1", got[3])
	}
	got[3][0] = 99
	if got[1][0] == 99 {
		t.Error("results are aliased: mutating subset 3 changed subset 1")
	}
}
