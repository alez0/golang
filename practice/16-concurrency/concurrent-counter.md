# Concurrent Counter

**Module:** 16-concurrency · **Difficulty:** Medium · **Target:** 25 min

## Theory

`count++` is **not** atomic: it is a load, an add, and a store. Two goroutines can both read
`5`, both write `6`, and one increment is lost. The Go memory model does not guarantee
visibility either, so you need synchronisation, not luck.

Two correct tools:

**Mutex.**
```go
type Counter struct {
    mu sync.Mutex
    n  int
}
func (c *Counter) Inc() { c.mu.Lock(); defer c.mu.Unlock(); c.n++ }
func (c *Counter) Value() int { c.mu.Lock(); defer c.mu.Unlock(); return c.n }
```

**Atomic.**
```go
type Counter struct{ n atomic.Int64 }
func (c *Counter) Inc() { c.n.Add(1) }
func (c *Counter) Value() int { return int(c.n.Load()) }
```

Both are fine; be able to say when you would pick each. Mutex when the critical section
touches several fields that must stay consistent; atomics for a single counter. Never mix
the two on the same field.

`sync.WaitGroup` coordinates the goroutines that call `Inc`. Pattern:

```go
var wg sync.WaitGroup
wg.Add(goroutines)
for g := 0; g < goroutines; g++ {
    go func() {
        defer wg.Done()
        for i := 0; i < perGoroutine; i++ { c.Inc() }
    }()
}
wg.Wait()
```

The `defer wg.Done()` is inside the closure — putting it in the loop body of the parent
would call `Done` before the goroutine runs.

`ParallelInc` must be deterministic: `n` total increments split across `goroutines`, with a
documented clamping rule for `goroutines < 1`.

## Task

Implement:

```go
type Counter struct { /* your fields */ }

func (c *Counter) Inc()
func (c *Counter) Add(delta int) int   // returns the new value
func (c *Counter) Value() int

func ParallelInc(c *Counter, n, goroutines int) error
```

- `Counter` must be safe for concurrent use and must not be copied (`go vet` copylocks).
- `ParallelInc` performs exactly `n` increments using at most `goroutines` goroutines.
- `ParallelInc` returns an error if `n < 0` (define `ErrNegativeCount`), and clamps
  `goroutines < 1` to 1.
- After `ParallelInc` returns, `c.Value()` must equal the starting value plus `n`.

## Examples

```
c := &Counter{}
ParallelInc(c, 1000, 8)   // nil
c.Value()                 // 1000

c := &Counter{}
ParallelInc(c, 5, 2)      // nil, +5
c.Add(3)                  // 8
c.Value()                 // 8

ParallelInc(c, -1, 4)     // ErrNegativeCount, no change
```

## Constraints

- `0 <= n <= 10^7` (keep the test suite fast; the tests use ≤ 10⁴)
- `1 <= goroutines <= 1000` after clamping.
- Must pass `go test -race`.

## Complexity target

- Time **O(n)** total increments, space **O(1)** plus goroutine stacks.

## Test cases (see `concurrent-counter_test.go`)

| case | assertion |
|------|-----------|
| 1000 incs, 8 goroutines | value 1000 |
| 10 incs, 1 goroutine | value 10 |
| 0 incs | value 0 |
| negative n | error, value unchanged |
| goroutines = 0 | clamped, value correct |
| concurrent `Add` | new value returned matches final count |
| `Value` while incrementing | never negative, ≤ final |

## Hints

1. Guard the struct with `sync.Mutex` or use `atomic.Int64`.
2. `Add` must return the **new** value; with a mutex, increment then return the field; with
   atomics, `int(c.n.Add(int64(delta)))`.
3. In `ParallelInc`, split the work: `base, rem := n/goroutines, n%goroutines`, giving the
   first `rem` goroutines one extra iteration.
4. `wg.Add(goroutines)` before the launch loop; `defer wg.Done()` as the first line of each
   goroutine.
5. Clamp inside the function: `if goroutines < 1 { goroutines = 1 }`, and guard `n == 0`
   (avoid dividing by zero and launching pointless goroutines).

## Follow-ups

- Replace the mutex with `atomic.Int64` and benchmark both.
- Add `Reset()` and explain why a concurrent `Reset` during `ParallelInc` is a design smell.
- Why can `sync.RWMutex` be slower here?
- Implement a sharded counter (one mutex per cache line) — when does it help?
- Is `Counter` safe to pass by value? Why does `go vet` complain?
