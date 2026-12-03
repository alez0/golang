package graphs

import "testing"

func TestCanFinish(t *testing.T) {
	tests := []struct {
		name       string
		numCourses int
		prereqs    [][2]int
		want       bool
	}{
		{"simple dependency", 2, [][2]int{{1, 0}}, true},
		{"two-cycle", 2, [][2]int{{1, 0}, {0, 1}}, false},
		{"diamond", 4, [][2]int{{1, 0}, {2, 0}, {3, 1}, {3, 2}}, true},
		{"single course", 1, nil, true},
		{"no courses", 0, nil, true},
		{"three-cycle", 3, [][2]int{{0, 1}, {1, 2}, {2, 0}}, false},
		{"chain", 3, [][2]int{{1, 0}, {2, 1}}, true},
		{"self-loop", 2, [][2]int{{0, 0}}, false},
		{"duplicate edge", 3, [][2]int{{1, 0}, {1, 0}, {2, 1}}, true},
		{"disconnected acyclic", 5, [][2]int{{1, 0}, {3, 2}}, true},
		{"cycle plus tail", 5, [][2]int{{1, 0}, {2, 1}, {3, 2}, {1, 3}, {4, 0}}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CanFinish(tt.numCourses, tt.prereqs); got != tt.want {
				t.Errorf("CanFinish(%d, %v) = %v, want %v", tt.numCourses, tt.prereqs, got, tt.want)
			}
		})
	}
}
