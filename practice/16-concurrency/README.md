# 16 · Concurrency

**Focus:** goroutines, `sync.WaitGroup`, mutexes, worker pools, context cancellation.
**Go APIs:** `go`, `sync.WaitGroup`, `sync.Mutex`, `sync/atomic`, `context`, channels.
**Target time:** 25–35 min per problem.

| # | Problem | Difficulty | Target |
|---|---------|-----------|--------|
| 1 | [worker-pool](worker-pool.md) | Medium | 35 min |
| 2 | [concurrent-counter](concurrent-counter.md) | Medium | 25 min |

**Always run this module with the race detector:** `make race`.

## Theory you must be able to recite

- `go f()` starts a goroutine; there is no join. The `main` function exiting kills every
  goroutine, so you must wait or block.
- `sync.WaitGroup`: `Add(n)` **before** starting the goroutines, `defer wg.Done()` inside,
  `wg.Wait()` in the parent. Calling `Add` inside a goroutine races with `Wait`.
- Channels: unbuffered sends block until a receiver is ready; buffered sends block when the
  buffer is full. **Only the sender closes.** Closing a channel twice panics; sending on a
  closed channel panics.
- `sync.Mutex` protects an invariant, not a variable. Never hold a lock across a channel
  send, a network call, or `time.Sleep` — it serialises everything and can deadlock.
- `sync.RWMutex` helps only when reads dominate *and* the read section is non-trivial.
- `sync/atomic` fits counters and flags; `atomic.Int64` (Go 1.19+) is cleaner than functions.
- `context.Context` is the cancellation and deadline carrier. Pass it as the first argument,
  check `ctx.Done()` in loops, and `defer cancel()` **always** — `go vet` enforces it.
- **Order preservation** across workers needs either index-tagged results or per-index
  output slots; a bare `results = append(results, ...)` races and loses order.

## Deterministic vs racy tests

Tests in this module are written to be deterministic: no sleeps used as synchronisation,
`-race` clean, ordered output expected. If your solution needs `time.Sleep` to pass, the
synchronisation is wrong.

## Review checklist

- [ ] Can write a bounded worker pool from memory.
- [ ] Knows when to prefer a mutex over a channel (and can defend either).
- [ ] Can explain the WaitGroup `Add`-before-`go` rule.
- [ ] `go test -race ./16-concurrency/` is clean.
