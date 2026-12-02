package lists

import (
	"reflect"
	"testing"
)

// collect flattens a list, failing the test instead of hanging forever
// if the solution accidentally created a cycle.
func collect(t *testing.T, head *ListNode) []int {
	t.Helper()
	out := []int{}
	seen := 0
	for n := head; n != nil; n = n.Next {
		seen++
		if seen > 10000 {
			t.Fatal("list looks cyclic: more than 10000 nodes")
		}
		out = append(out, n.Val)
	}
	return out
}

func TestReverseList(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"three", []int{1, 2, 3}, []int{3, 2, 1}},
		{"single", []int{1}, []int{1}},
		{"empty", nil, []int{}},
		{"two", []int{1, 2}, []int{2, 1}},
		{"five", []int{1, 2, 3, 4, 5}, []int{5, 4, 3, 2, 1}},
		{"duplicates", []int{7, 7, 7}, []int{7, 7, 7}},
		{"negatives", []int{-1, 0, 1}, []int{1, 0, -1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := collect(t, ReverseList(NewList(tt.in...)))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ReverseList(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
