package fundamentals

import "testing"

func TestReverseInt(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want int
	}{
		{"zero", 0, 0},
		{"single digit", 7, 7},
		{"positive", 123, 321},
		{"negative", -123, -321},
		{"trailing zero", 120, 21},
		{"negative trailing zero", -120, -21},
		{"all trailing zeros", 1000, 1},
		{"int32 boundary", 1463847412, 2147483641},
		{"negative int32 boundary", -1463847412, -2147483641},
		{"palindrome", 1001, 1001},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ReverseInt(tt.n); got != tt.want {
				t.Errorf("ReverseInt(%d) = %d, want %d", tt.n, got, tt.want)
			}
		})
	}
}
