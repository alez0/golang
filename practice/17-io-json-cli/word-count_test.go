package iojson

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

type failingReader struct {
	data string
	err  error
}

func (f *failingReader) Read(p []byte) (int, error) {
	if f.data == "" {
		return 0, f.err
	}
	n := copy(p, f.data)
	f.data = f.data[n:]
	return n, nil
}

func TestTopWords(t *testing.T) {
	tests := []struct {
		name  string
		input string
		n     int
		want  []WordCount
	}{
		{
			name:  "prose",
			input: "The quick brown fox. The lazy dog! The fox.",
			n:     3,
			want: []WordCount{
				{Word: "the", Count: 3},
				{Word: "fox", Count: 2},
				{Word: "brown", Count: 1},
			},
		},
		{
			name:  "empty",
			input: "",
			n:     5,
			want:  []WordCount{},
		},
		{
			name:  "only whitespace",
			input: "   \n\t ",
			n:     5,
			want:  []WordCount{},
		},
		{
			name:  "case folding",
			input: "Go go GO",
			n:     1,
			want:  []WordCount{{Word: "go", Count: 3}},
		},
		{
			name:  "hyphen splits words",
			input: "well-known",
			n:     2,
			want: []WordCount{
				{Word: "known", Count: 1},
				{Word: "well", Count: 1},
			},
		},
		{
			name:  "n is zero",
			input: "a b c",
			n:     0,
			want:  []WordCount{},
		},
		{
			name:  "n larger than distinct",
			input: "a a b",
			n:     10,
			want: []WordCount{
				{Word: "a", Count: 2},
				{Word: "b", Count: 1},
			},
		},
		{
			name:  "digits are separators",
			input: "abc123def",
			n:     2,
			want: []WordCount{
				{Word: "abc", Count: 1},
				{Word: "def", Count: 1},
			},
		},
		{
			name:  "unicode letters",
			input: "Café café",
			n:     1,
			want:  []WordCount{{Word: "café", Count: 2}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := TopWords(strings.NewReader(tt.input), tt.n)
			if err != nil {
				t.Fatalf("TopWords(%q, %d) returned error: %v", tt.input, tt.n, err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("TopWords(%q, %d) = %v, want %v", tt.input, tt.n, got, tt.want)
			}
			if len(tt.want) > 0 && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("TopWords(%q, %d) = %v, want %v", tt.input, tt.n, got, tt.want)
			}
		})
	}
}

func TestTopWordsReadError(t *testing.T) {
	sentinel := errors.New("disk on fire")
	_, err := TopWords(&failingReader{err: sentinel}, 3)
	if err == nil {
		t.Fatal("TopWords returned nil error for a failing reader")
	}
	if !errors.Is(err, sentinel) {
		t.Errorf("error = %v, want it to wrap the reader error", err)
	}
}
