package bits

import "testing"

func TestSingleNumber(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{"classic", []int{2, 2, 1}, 1},
		{"longer", []int{4, 1, 2, 1, 2}, 4},
		{"single", []int{1}, 1},
		{"negatives", []int{-1, -1, -2}, -2},
		{"zero pair", []int{0, 0, 5}, 5},
		{"unique first", []int{7, 3, 7}, 3},
		{"unique last", []int{1, 2, 3, 2, 1}, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SingleNumber(tt.nums); got != tt.want {
				t.Errorf("SingleNumber(%v) = %d, want %d", tt.nums, got, tt.want)
			}
		})
	}
}
