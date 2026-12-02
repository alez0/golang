package conc

import "errors"

// ErrNegativeCount is returned by ParallelInc when n is negative.
var ErrNegativeCount = errors.New("negative count")

// Counter is a concurrency-safe counter.
//
// TODO: add fields (sync.Mutex + int, or atomic.Int64) and implement
// the methods below. Do not copy a Counter after first use.
type Counter struct {
}

// Inc increments the counter by one.
//
// TODO: implement.
func (c *Counter) Inc() {
}

// Add adds delta and returns the new value.
//
// TODO: implement.
func (c *Counter) Add(delta int) int {
	return 0
}

// Value returns the current value.
//
// TODO: implement.
func (c *Counter) Value() int {
	return 0
}

// ParallelInc performs n increments across at most goroutines goroutines.
// It returns ErrNegativeCount for n < 0.
//
// TODO: implement.
func ParallelInc(c *Counter, n, goroutines int) error {
	return nil
}
