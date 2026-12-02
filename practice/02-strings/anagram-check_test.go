package strs

import "testing"

func TestIsAnagram(t *testing.T) {
	tests := []struct {
		name string
		a    string
		b    string
		want bool
	}{
		{"classic", "listen", "silent", true},
		{"not an anagram", "rat", "car", false},
		{"both empty", "", "", true},
		{"one empty", "", "a", false},
		{"same length different counts", "aab", "abb", false},
		{"different length", "abc", "ab", false},
		{"reversed", "abc", "cba", true},
		{"single char", "a", "a", true},
		{"repeated letters", "aaabbb", "bbbaaa", true},
		{"one letter off", "abcde", "abcdd", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsAnagram(tt.a, tt.b); got != tt.want {
				t.Errorf("IsAnagram(%q, %q) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
