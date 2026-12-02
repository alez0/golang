# 05 · Sorting & Searching

**Focus:** binary search invariants, `sort` package, interval merging.
**Go APIs:** `sort.Ints`, `sort.Slice`, `sort.SliceStable`, `sort.Search`, `slices.SortFunc`.
**Target time:** 15–25 min per problem.

| # | Problem | Difficulty | Target |
|---|---------|-----------|--------|
| 1 | [binary-search](binary-search.md) | Easy | 15 min |
| 2 | [merge-intervals](merge-intervals.md) | Medium | 25 min |

## Theory you must be able to recite

- **Binary search** requires a sorted (or monotone-predicate) search space. Two flavours:
  - closed interval `[lo, hi]` with `for lo <= hi` and `hi = mid-1` / `lo = mid+1`;
  - half-open `[lo, hi)` with `for lo < hi` and `hi = mid` / `lo = mid+1`.
  Pick one and never mix them. Mixing is the #1 source of infinite loops.
- `mid := lo + (hi-lo)/2` avoids overflow; `(lo+hi)/2` overflows for large `int` in other
  languages (Go's `int` is 64-bit, but say it anyway — it is expected knowledge).
- `sort.Slice(v, func(i, j int) bool { ... })` — the `Less` function must be a **strict
  weak ordering**. Returning `true` for equal elements gives undefined behaviour.
- `sort.SliceStable` preserves the original order of equal elements; use it for multi-key
  sorts where earlier keys already ordered the slice.
- `sort.Search(n, func(i int) bool)` returns the smallest `i` where the predicate is true;
  the predicate must be monotone (`false...false, true...true`).
- Intervals: sort by start, then merge while `next.start <= current.end` (inclusive).

## Common pitfalls

- Recomputing `sort.Slice` in a loop.
- Comparing floats with `==` in a comparator.
- Merging only when `next.start < current.end`, dropping touching intervals like `[1,3],[3,5]`.
- Binary searching an unsorted slice — always state the precondition.

## Review checklist

- [ ] Can write closed-interval binary search from memory, correctly.
- [ ] Knows `sort.Slice` takes a closure and mutates in place.
- [ ] Can explain why interval merging needs a sort first.
- [ ] Re-solved one problem from a blank file.
