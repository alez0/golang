package arrs

import (
	"reflect"
	"testing"
)

func TestTwoSum(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		target int
		want   []int
	}{
		{"classic", []int{2, 7, 11, 15}, 9, []int{0, 1}},
		{"middle pair", []int{3, 2, 4}, 6, []int{1, 2}},
		{"duplicate values", []int{3, 3}, 6, []int{0, 1}},
		{"negative numbers", []int{-1, -2, -3, -4, -5}, -8, []int{2, 4}},
		{"zero pair", []int{0, 4, 3, 0}, 0, []int{0, 3}},
		{"no solution", []int{1, 2}, 10, nil},
		{"empty", []int{}, 5, nil},
		{"single element cannot pair with itself", []int{5}, 10, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TwoSum(tt.nums, tt.target)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("TwoSum(%v, %d) = %v, want %v", tt.nums, tt.target, got, tt.want)
			}
		})
	}
}
