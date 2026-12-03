package iojson

import "io"

// WordCount is one row of the result table.
type WordCount struct {
	Word  string
	Count int
}

// TopWords returns the n most frequent words in r, lowercased, ordered by
// count descending then word ascending. A word is a maximal run of
// Unicode letters. It returns a non-nil error if reading r fails.
//
// TODO: implement. The tests in word-count_test.go are the contract.
func TopWords(r io.Reader, n int) ([]WordCount, error) {
	return nil, nil
}
