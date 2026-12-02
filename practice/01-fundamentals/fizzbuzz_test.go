package fundamentals

import (
	"reflect"
	"testing"
)

func TestFizzBuzz(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want []string
	}{
		{
			name: "zero",
			n:    0,
			want: []string{},
		},
		{
			name: "negative",
			n:    -3,
			want: []string{},
		},
		{
			name: "single one",
			n:    1,
			want: []string{"1"},
		},
		{
			name: "up to five",
			n:    5,
			want: []string{"1", "2", "Fizz", "4", "Buzz"},
		},
		{
			name: "up to fifteen",
			n:    15,
			want: []string{
				"1", "2", "Fizz", "4", "Buzz",
				"Fizz", "7", "8", "Fizz", "Buzz",
				"11", "Fizz", "13", "14", "FizzBuzz",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FizzBuzz(tt.n)
			if len(got) != len(tt.want) {
				t.Fatalf("FizzBuzz(%d) returned %d values, want %d: %v", tt.n, len(got), len(tt.want), got)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("FizzBuzz(%d) = %v, want %v", tt.n, got, tt.want)
			}
		})
	}
}
