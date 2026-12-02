package conc

import (
	"errors"
	"testing"
)

func TestParallelInc(t *testing.T) {
	tests := []struct {
		name       string
		n          int
		goroutines int
	}{
		{"thousand over eight", 1000, 8},
		{"ten over one", 10, 1},
		{"zero", 0, 4},
		{"uneven split", 101, 7},
		{"goroutines clamped", 50, 0},
		{"goroutines negative", 50, -3},
		{"single increment", 1, 16},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Counter{}
			if err := ParallelInc(c, tt.n, tt.goroutines); err != nil {
				t.Fatalf("ParallelInc(%d, %d) = %v, want nil", tt.n, tt.goroutines, err)
			}
			if got := c.Value(); got != tt.n {
				t.Errorf("Value() = %d, want %d", got, tt.n)
			}
		})
	}
}

func TestParallelIncNegative(t *testing.T) {
	c := &Counter{}
	err := ParallelInc(c, -1, 4)
	if !errors.Is(err, ErrNegativeCount) {
		t.Fatalf("ParallelInc(-1) = %v, want ErrNegativeCount", err)
	}
	if got := c.Value(); got != 0 {
		t.Errorf("Value() = %d after rejected call, want 0", got)
	}
}

func TestCounterAddAndValue(t *testing.T) {
	c := &Counter{}
	if got := c.Add(5); got != 5 {
		t.Errorf("Add(5) = %d, want 5", got)
	}
	if got := c.Add(-2); got != 3 {
		t.Errorf("Add(-2) = %d, want 3", got)
	}
	if got := c.Value(); got != 3 {
		t.Errorf("Value() = %d, want 3", got)
	}
	c.Inc()
	if got := c.Value(); got != 4 {
		t.Errorf("Value() after Inc = %d, want 4", got)
	}
}

func TestCounterNoLostUpdates(t *testing.T) {
	const (
		goroutines = 16
		perG       = 500
	)
	c := &Counter{}
	if err := ParallelInc(c, goroutines*perG, goroutines); err != nil {
		t.Fatalf("ParallelInc: %v", err)
	}
	if got := c.Value(); got != goroutines*perG {
		t.Fatalf("Value() = %d, want %d (lost updates)", got, goroutines*perG)
	}

	// A second round on the same counter must accumulate.
	if err := ParallelInc(c, 100, 4); err != nil {
		t.Fatalf("second ParallelInc: %v", err)
	}
	if got, want := c.Value(), goroutines*perG+100; got != want {
		t.Errorf("Value() after second round = %d, want %d", got, want)
	}
}

func TestCounterReadWhileWriting(t *testing.T) {
	c := &Counter{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 500; i++ {
			c.Inc()
		}
	}()
	for {
		select {
		case <-done:
			if got := c.Value(); got != 500 {
				t.Errorf("final Value() = %d, want 500", got)
			}
			return
		default:
			if v := c.Value(); v < 0 || v > 500 {
				t.Errorf("Value() out of range during writes: %d", v)
				return
			}
		}
	}
}
