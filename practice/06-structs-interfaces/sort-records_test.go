package structs

import (
	"reflect"
	"sort"
	"testing"
)

func sampleRecords() []Record {
	return []Record{
		{Name: "Alice", Score: 90},
		{Name: "Bob", Score: 85},
		{Name: "Cara", Score: 90},
		{Name: "Dan", Score: 70},
		{Name: "Eve", Score: 85},
	}
}

func TestSortRecords(t *testing.T) {
	tests := []struct {
		name string
		in   []Record
		want []Record
	}{
		{
			name: "mixed scores",
			in:   sampleRecords(),
			want: []Record{
				{Name: "Alice", Score: 90},
				{Name: "Cara", Score: 90},
				{Name: "Bob", Score: 85},
				{Name: "Eve", Score: 85},
				{Name: "Dan", Score: 70},
			},
		},
		{
			name: "all equal scores sorted by name",
			in: []Record{
				{Name: "Zoe", Score: 50},
				{Name: "Amy", Score: 50},
				{Name: "Mia", Score: 50},
			},
			want: []Record{
				{Name: "Amy", Score: 50},
				{Name: "Mia", Score: 50},
				{Name: "Zoe", Score: 50},
			},
		},
		{
			name: "negative scores",
			in: []Record{
				{Name: "A", Score: -1},
				{Name: "B", Score: 0},
				{Name: "C", Score: -10},
			},
			want: []Record{
				{Name: "B", Score: 0},
				{Name: "A", Score: -1},
				{Name: "C", Score: -10},
			},
		},
		{
			name: "single",
			in:   []Record{{Name: "Solo", Score: 1}},
			want: []Record{{Name: "Solo", Score: 1}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := append([]Record{}, tt.in...)
			got := SortRecords(tt.in)
			if len(got) != len(tt.want) {
				t.Fatalf("SortRecords() returned %d records, want %d: %v", len(got), len(tt.want), got)
			}
			if len(tt.want) > 0 && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SortRecords() = %v, want %v", got, tt.want)
			}
			if !reflect.DeepEqual(tt.in, original) {
				t.Errorf("SortRecords mutated its input: %v -> %v", original, tt.in)
			}
		})
	}
}

func TestSortRecordsEmpty(t *testing.T) {
	if got := SortRecords(nil); len(got) != 0 {
		t.Errorf("SortRecords(nil) = %v, want empty", got)
	}
	if got := SortRecords([]Record{}); len(got) != 0 {
		t.Errorf("SortRecords(empty) = %v, want empty", got)
	}
}

func TestByScoreImplementsSortInterface(t *testing.T) {
	var _ sort.Interface = ByScore{}

	recs := sampleRecords()
	sort.Sort(ByScore(recs))
	want := []Record{
		{Name: "Alice", Score: 90},
		{Name: "Cara", Score: 90},
		{Name: "Bob", Score: 85},
		{Name: "Eve", Score: 85},
		{Name: "Dan", Score: 70},
	}
	if !reflect.DeepEqual(recs, want) {
		t.Errorf("sort.Sort(ByScore(...)) = %v, want %v", recs, want)
	}
	if !sort.IsSorted(ByScore(recs)) {
		t.Error("sort.IsSorted(ByScore(...)) = false after sorting")
	}
}

func TestByScoreLenAndSwap(t *testing.T) {
	recs := ByScore{{Name: "A", Score: 1}, {Name: "B", Score: 2}}
	if got := recs.Len(); got != 2 {
		t.Errorf("Len() = %d, want 2", got)
	}
	recs.Swap(0, 1)
	if recs[0].Name != "B" || recs[1].Name != "A" {
		t.Errorf("Swap did not exchange elements: %v", recs)
	}
}
