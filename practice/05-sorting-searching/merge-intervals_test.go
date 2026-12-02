package sortsearch

import (
	"reflect"
	"testing"
)

func TestMergeIntervals(t *testing.T) {
	tests := []struct {
		name string
		in   [][2]int
		want [][2]int
	}{
		{
			name: "classic",
			in:   [][2]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}},
			want: [][2]int{{1, 6}, {8, 10}, {15, 18}},
		},
		{
			name: "touching",
			in:   [][2]int{{1, 4}, {4, 5}},
			want: [][2]int{{1, 5}},
		},
		{
			name: "single",
			in:   [][2]int{{1, 2}},
			want: [][2]int{{1, 2}},
		},
		{
			name: "unsorted",
			in:   [][2]int{{5, 7}, {1, 3}},
			want: [][2]int{{1, 3}, {5, 7}},
		},
		{
			name: "nested",
			in:   [][2]int{{1, 10}, {2, 3}},
			want: [][2]int{{1, 10}},
		},
		{
			name: "disjoint",
			in:   [][2]int{{1, 2}, {3, 4}},
			want: [][2]int{{1, 2}, {3, 4}},
		},
		{
			name: "empty",
			in:   [][2]int{},
			want: [][2]int{},
		},
		{
			name: "chain",
			in:   [][2]int{{1, 4}, {0, 2}, {3, 5}},
			want: [][2]int{{0, 5}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := append([][2]int{}, tt.in...)
			got := MergeIntervals(tt.in)
			if len(got) != len(tt.want) {
				t.Fatalf("MergeIntervals(%v) returned %d intervals, want %d: %v", tt.in, len(got), len(tt.want), got)
			}
			if len(tt.want) > 0 && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("MergeIntervals(%v) = %v, want %v", tt.in, got, tt.want)
			}
			if !reflect.DeepEqual(tt.in, original) {
				t.Errorf("MergeIntervals mutated its input: %v -> %v", original, tt.in)
			}
		})
	}
}
