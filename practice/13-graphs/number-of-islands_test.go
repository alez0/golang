package graphs

import (
	"reflect"
	"testing"
)

func grid(rows ...string) [][]byte {
	out := make([][]byte, len(rows))
	for i, r := range rows {
		out[i] = []byte(r)
	}
	return out
}

func cloneGrid(g [][]byte) [][]byte {
	if g == nil {
		return nil
	}
	out := make([][]byte, len(g))
	for i, row := range g {
		out[i] = append([]byte(nil), row...)
	}
	return out
}

func TestNumIslands(t *testing.T) {
	tests := []struct {
		name string
		in   [][]byte
		want int
	}{
		{
			name: "one big island",
			in: grid(
				"11110",
				"11010",
				"11000",
				"00000",
			),
			want: 1,
		},
		{
			name: "three islands",
			in: grid(
				"11000",
				"11000",
				"00100",
				"00011",
			),
			want: 3,
		},
		{
			name: "diagonal does not connect",
			in:   grid("10", "01"),
			want: 2,
		},
		{
			name: "single water",
			in:   grid("0"),
			want: 0,
		},
		{
			name: "single land",
			in:   grid("1"),
			want: 1,
		},
		{
			name: "empty grid",
			in:   [][]byte{},
			want: 0,
		},
		{
			name: "all land",
			in: grid(
				"111",
				"111",
				"111",
			),
			want: 1,
		},
		{
			name: "checkerboard",
			in:   grid("10", "01"),
			want: 2,
		},
		{
			name: "split by a water row",
			in: grid(
				"1101",
				"0111",
				"0000",
				"0111",
			),
			want: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := cloneGrid(tt.in)
			got := NumIslands(tt.in)
			if got != tt.want {
				t.Errorf("NumIslands(%q) = %d, want %d", tt.in, got, tt.want)
			}
			if !reflect.DeepEqual(tt.in, original) {
				t.Errorf("NumIslands mutated its input: %q -> %q", original, tt.in)
			}
		})
	}
}
