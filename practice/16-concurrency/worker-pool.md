# Worker Pool

**Module:** 16-concurrency · **Difficulty:** Medium · **Target:** 35 min

## Theory

A worker pool bounds concurrency: `w` goroutines consume jobs from a channel and write
results back. Three correctness rules:

1. **Exactly one closer per channel.** The producer closes the `jobs` channel after sending
   everything; workers `range` over it and exit when it is closed. Never close from the
   consumer side.
2. **Wait, then close results.** Some goroutine must `wg.Wait()` and then `close(results)`,
   otherwise the collector either deadlocks or reads after close. Put that in its own
   goroutine, since the caller must also consume.
3. **Order preservation** is the twist in this exercise. Channels do not preserve order, so
   each job carries its index and the result is written into a pre-sized slice:
   `out[i] = work(jobs[i])`. Distinct indices are distinct memory locations, so no mutex is
   needed — this is the "share memory by communicating, or at least by disjoint slots" idea.

Alternatives worth mentioning:

- `results := make([]int, len(jobs))` + `wg` per worker, no results channel at all.
- A semaphore (`chan struct{}` of capacity `w`) with one goroutine per job — simpler when
  jobs are few and expensive.
- `errgroup.Group` (`golang.org/x/sync/errgroup`) for error propagation — not stdlib.

The edge cases the tests check: empty input, `workers > len(jobs)`, `workers <= 0`, and that
`work` is called exactly once per job.

## Task

Implement:

```go
func ProcessAll(jobs []int, workers int, work func(int) int) []int
```

- Apply `work` to every job and return the results **in the original order**.
- Run at most `workers` calls to `work` concurrently.
- `workers < 1` is treated as `1` (do not panic).
- Empty `jobs` returns an empty slice without starting goroutines.
- `work` must be called exactly once per element.
- Must be race-free (`go test -race`).

## Examples

```
ProcessAll([1,2,3,4], 2, func(n int) int { return n*n }) -> [1,4,9,16]
ProcessAll([], 4, f)                                     -> []
ProcessAll([5], 0, f)                                    -> [f(5)]
```

## Constraints

- `0 <= len(jobs) <= 10^5`
- `1 <= workers <= 100` (values < 1 are clamped to 1)
- `work` is pure and safe for concurrent use.

## Complexity target

- Time **O(len(jobs)/workers · cost(work))**, space **O(len(jobs))** for the results.

## Test cases (see `worker-pool_test.go`)

| case | assertion |
|------|-----------|
| squares, 4 jobs, 2 workers | `[1,4,9,16]` |
| 100 jobs, 8 workers | order preserved, each job once |
| empty jobs | length 0 |
| `workers = 0` | still runs, results correct |
| `workers = 1000` > jobs | results correct |
| call counter | exactly `len(jobs)` calls |
| single job | `[f(job)]` |

## Hints

1. `out := make([]int, len(jobs))`.
2. `var wg sync.WaitGroup`; `wg.Add(workers)` before launching.
3. Each worker: `for i := range jobs { out[i] = work(jobs[i]) }` — no channel needed at all
   for this shape. That is the simplest correct answer; a jobs channel is also acceptable.
4. If you do use a channel: `jobsCh := make(chan int)`, a producer goroutine that closes it,
   and `wg.Wait()` + `close(outCh)` in a separate goroutine.
5. Clamp: `if workers < 1 { workers = 1 }`; `if workers > len(jobs) { workers = len(jobs) }`.

## Follow-ups

- Propagate the first error and cancel the rest (`context.WithCancel` + a results struct).
- Return results **as they complete**, not in order — how do you make the output
  deterministic for testing?
- Add a per-job timeout: which goroutine observes `ctx.Done()`, and what happens to a stuck
  `work` call?
- Compare `workers=1` throughput with a sequential loop; where does the overhead come from?
- Implement a rate limiter with `time.Ticker` and explain why `time.After` in a loop is a
  leak.
