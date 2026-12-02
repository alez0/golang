package mapset

import "testing"

func TestFirstUniqueChar(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want int
	}{
		{"first char unique", "leetcode", 0},
		{"unique in the middle", "loveleetcode", 2},
		{"all repeat", "aabb", -1},
		{"empty", "", -1},
		{"single char", "z", 0},
		{"last char unique", "dddccdbba", 8},
		{"unique at index 3", "abacabad", 3},
		{"repeated single char", "aaaa", -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FirstUniqueChar(tt.s); got != tt.want {
				t.Errorf("FirstUniqueChar(%q) = %d, want %d", tt.s, got, tt.want)
			}
		})
	}
}
