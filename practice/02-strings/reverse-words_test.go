package strs

import "testing"

func TestReverseWords(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain sentence", "the sky is blue", "blue is sky the"},
		{"extra spacing", "  hello   world  ", "world hello"},
		{"inner runs", "a good   example", "example good a"},
		{"single word", "single", "single"},
		{"empty", "", ""},
		{"only whitespace", "   \t\n ", ""},
		{"four words", "one two three four", "four three two one"},
		{"newlines", "line one\nline two", "two line one line"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ReverseWords(tt.in); got != tt.want {
				t.Errorf("ReverseWords(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
