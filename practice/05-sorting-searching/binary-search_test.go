package sortsearch

import "testing"

func TestBinarySearch(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		target int
		want   int
	}{
		{"middle", []int{1, 3, 5, 7, 9, 11}, 7, 3},
		{"first", []int{1, 3, 5, 7, 9, 11}, 1, 0},
		{"last", []int{1, 3, 5, 7, 9, 11}, 11, 5},
		{"absent between", []int{1, 3, 5, 7, 9, 11}, 4, -1},
		{"empty", []int{}, 5, -1},
		{"single present", []int{1}, 1, 0},
		{"single absent", []int{1}, 0, -1},
		{"target is last of five", []int{1, 2, 3, 4, 5}, 5, 4},
		{"negative values", []int{-5, -3, -1}, -3, 1},
		{"below range", []int{2, 4, 6}, 1, -1},
		{"above range", []int{2, 4, 6}, 7, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := BinarySearch(tt.nums, tt.target); got != tt.want {
				t.Errorf("BinarySearch(%v, %d) = %d, want %d", tt.nums, tt.target, got, tt.want)
			}
		})
	}
}

func TestBinarySearchDuplicates(t *testing.T) {
	nums := []int{1, 2, 2, 2, 3}
	got := BinarySearch(nums, 2)
	if got < 0 || got >= len(nums) {
		t.Fatalf("BinarySearch(%v, 2) = %d, want an index in [1,3]", nums, got)
	}
	if nums[got] != 2 {
		t.Errorf("BinarySearch returned index %d holding %d, want value 2", got, nums[got])
	}
}
