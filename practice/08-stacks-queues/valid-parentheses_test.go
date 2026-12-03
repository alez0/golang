package stacks

import "testing"

func TestValidParentheses(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{"simple pair", "()", true},
		{"three pairs", "()[]{}", true},
		{"wrong type", "(]", false},
		{"interleaved", "([)]", false},
		{"nested", "{[]}", true},
		{"empty", "", true},
		{"unmatched opener", "(", false},
		{"closer first", ")(", false},
		{"only openers", "(((", false},
		{"extra closer", "(){}}{", false},
		{"deep nesting", "(((((((((())))))))))", true},
		{"nested then closed", "[({})]", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidParentheses(tt.s); got != tt.want {
				t.Errorf("ValidParentheses(%q) = %v, want %v", tt.s, got, tt.want)
			}
		})
	}
}
