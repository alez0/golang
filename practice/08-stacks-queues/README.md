# 08 · Stacks & Queues

**Focus:** LIFO/FIFO via slices, matching brackets, monotonic stacks.
**Go APIs:** slice append/pop, `container/list` (doubly linked), `container/ring`.
**Target time:** 15–25 min per problem.

| # | Problem | Difficulty | Target |
|---|---------|-----------|--------|
| 1 | [valid-parentheses](valid-parentheses.md) | Easy | 15 min |
| 2 | [daily-temperatures](daily-temperatures.md) | Medium | 25 min |

## Theory you must be able to recite

- Go has no built-in stack type. Idiomatic stack: `s = append(s, x)` to push,
  `x = s[len(s)-1]; s = s[:len(s)-1]` to pop. Always check `len(s) > 0` first.
- `append` + `s[:len(s)-1]` never shrinks the backing array, so a long-lived stack keeps
  memory. `s = nil` when done if that matters.
- A queue as `s = s[1:]` is O(1) per pop but leaks the head of the backing array; for a
  long-lived queue implement a **ring buffer** with head/tail indices, or use two stacks.
- **Two-stack queue**: push onto `in`; on pop, if `out` is empty, drain `in` into `out`.
  Amortised O(1) per operation, which is the point to explain.
- **Monotonic stack**: keep indices whose values are decreasing (or increasing). When a
  new value breaks the order, pop and answer for the popped index. Each index is pushed
  and popped at most once → O(n) total.

## Common pitfalls

- Popping an empty stack → index out of range panic. Guard it.
- Forgetting to check the stack is empty at the end (unmatched openers).
- Using a stack when the answer needs indices, then losing the index by storing values.
- Copying a `sync.Mutex`-containing struct; not relevant here but comes back in module 16.

## Review checklist

- [ ] Can write push/pop/peek from memory without panicking.
- [ ] Can explain the amortised O(1) of the two-stack queue.
- [ ] Can state why the monotonic stack is O(n), not O(n²).
- [ ] Re-solved one problem from a blank file.
