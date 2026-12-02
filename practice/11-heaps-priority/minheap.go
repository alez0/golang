package heaps

// IntMinHeap is a min-heap of ints. It implements heap.Interface.
//
// This file is reference scaffolding: rewrite it from memory before an
// interview, because judges do not hand it to you.
type IntMinHeap []int

// Len returns the number of elements in the heap.
func (h IntMinHeap) Len() int { return len(h) }

// Less reports whether the element at i must sort before the element at j.
// Using < makes this a min-heap.
func (h IntMinHeap) Less(i, j int) bool { return h[i] < h[j] }

// Swap exchanges the elements at i and j.
func (h IntMinHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

// Push appends x. Called by heap.Push, not by callers directly.
func (h *IntMinHeap) Push(x any) {
	*h = append(*h, x.(int))
}

// Pop removes and returns the last element. heap.Pop swaps the root to the
// end before calling this, so it returns the minimum.
func (h *IntMinHeap) Pop() any {
	old := *h
	n := len(old)
	v := old[n-1]
	*h = old[:n-1]
	return v
}
