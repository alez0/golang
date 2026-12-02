package lists

import (
	"reflect"
	"testing"
)

func TestMergeTwoLists(t *testing.T) {
	tests := []struct {
		name string
		a    []int
		b    []int
		want []int
	}{
		{"classic", []int{1, 2, 4}, []int{1, 3, 4}, []int{1, 1, 2, 3, 4, 4}},
		{"both empty", nil, nil, []int{}},
		{"first empty", nil, []int{0}, []int{0}},
		{"second empty", []int{0}, nil, []int{0}},
		{"disjoint", []int{1, 2}, []int{3, 4}, []int{1, 2, 3, 4}},
		{"single swap", []int{5}, []int{1}, []int{1, 5}},
		{"all equal", []int{1, 1}, []int{1, 1}, []int{1, 1, 1, 1}},
		{"negatives", []int{-3, -1}, []int{-2, 0}, []int{-3, -2, -1, 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := collect(t, MergeTwoLists(NewList(tt.a...), NewList(tt.b...)))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("MergeTwoLists(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
