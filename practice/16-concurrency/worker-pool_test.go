package conc

import (
	"reflect"
	"sync/atomic"
	"testing"
)

func square(n int) int { return n * n }

func TestProcessAll(t *testing.T) {
	tests := []struct {
		name    string
		jobs    []int
		workers int
	}{
		{"squares with 2 workers", []int{1, 2, 3, 4}, 2},
		{"more workers than jobs", []int{1, 2, 3}, 1000},
		{"single worker", []int{4, 5, 6}, 1},
		{"zero workers clamps to one", []int{1, 2}, 0},
		{"negative workers clamps to one", []int{1, 2}, -5},
		{"hundred jobs", makeRange(1, 100), 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := make([]int, len(tt.jobs))
			for i, j := range tt.jobs {
				want[i] = square(j)
			}

			got := ProcessAll(tt.jobs, tt.workers, square)
			if len(got) != len(want) {
				t.Fatalf("ProcessAll returned %d results, want %d", len(got), len(want))
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("ProcessAll = %v, want %v", got, want)
			}
		})
	}
}

func TestProcessAllEmpty(t *testing.T) {
	got := ProcessAll(nil, 4, square)
	if len(got) != 0 {
		t.Errorf("ProcessAll(nil) = %v, want empty", got)
	}
	got = ProcessAll([]int{}, 4, square)
	if len(got) != 0 {
		t.Errorf("ProcessAll(empty) = %v, want empty", got)
	}
}

func TestProcessAllCallsWorkOncePerJob(t *testing.T) {
	jobs := makeRange(1, 64)
	var calls atomic.Int64

	got := ProcessAll(jobs, 8, func(n int) int {
		calls.Add(1)
		return n * 2
	})

	if int(calls.Load()) != len(jobs) {
		t.Errorf("work was called %d times, want %d", calls.Load(), len(jobs))
	}
	for i, v := range got {
		if v != jobs[i]*2 {
			t.Errorf("result[%d] = %d, want %d", i, v, jobs[i]*2)
			break
		}
	}
}

func TestProcessAllSingleJob(t *testing.T) {
	got := ProcessAll([]int{9}, 4, square)
	if !reflect.DeepEqual(got, []int{81}) {
		t.Errorf("ProcessAll([9]) = %v, want [81]", got)
	}
}

func makeRange(from, to int) []int {
	out := make([]int, 0, to-from+1)
	for i := from; i <= to; i++ {
		out = append(out, i)
	}
	return out
}
