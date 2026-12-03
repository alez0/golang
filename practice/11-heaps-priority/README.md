# 11 · Heaps & Priority Queues

**Focus:** `container/heap`, top-K selection, O(n log k) thinking.
**Go APIs:** `container/heap` (`Init`, `Push`, `Pop`, `Fix`, `Remove`).
**Target time:** 20–30 min per problem.

| # | Problem | Difficulty | Target |
|---|---------|-----------|--------|
| 1 | [kth-largest](kth-largest.md) | Medium | 25 min |
| 2 | [top-k-frequent](top-k-frequent.md) | Medium | 30 min |

`minheap.go` contains a complete, documented `IntMinHeap`. It is scaffolding: the exercise
is to be able to rewrite that boilerplate from memory, because online tests will not give it
to you.

## Theory you must be able to recite

- `container/heap` needs **five methods**: `Len() int`, `Less(i, j int) bool`,
  `Swap(i, j int)`, `Push(x any)`, `Pop() any`. The last two must have **pointer**
  receivers, because they change the length.
- The heap is a **min-heap** when `Less` is `<`. Flip to `>` for a max-heap.
- `heap.Init(&h)` for an existing slice; `heap.Push(&h, x)`; `heap.Pop(&h)` returns `any`.
  All of these are package functions, not methods — a common slip.
- **Top-K largest** uses a **min-heap of size k**: the smallest of the current best k sits
  at the root and is evicted. Keeping k elements gives O(n log k) time and O(k) space.
- **Top-K smallest** uses a max-heap of size k. Getting this backwards is the classic bug.
- Sorting is O(n log n); a heap is O(n log k). For k ≪ n that matters, and being able to
  say *why* is worth more than the code.
- `heap.Fix` after mutating an element's priority; `heap.Remove` to delete at an index.

## Common pitfalls

- Implementing `Push` on a value receiver → the length never changes.
- Forgetting `heap.Init` after filling the slice directly.
- Type-asserting `Pop()`'s result without checking: `v := heap.Pop(&h).(int)` panics if the
  heap holds something else.
- Using a max-heap for "k largest" and then having to extract everything.
- Assuming a heap is sorted — it is not. Only the root is guaranteed.

## Review checklist

- [ ] Can write the five heap methods from a blank file in under 5 minutes.
- [ ] Can explain min-heap-for-k-largest without hesitating.
- [ ] Knows the complexity of heap.Push/Pop (O(log n)) and heap.Init (O(n)).
- [ ] Re-solved one problem from a blank file.
