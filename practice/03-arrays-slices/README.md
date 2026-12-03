# 03 · Arrays & Slices

**Focus:** two pointers, prefix sums, Kadane's algorithm, in-place mutation.
**Go APIs:** `make`, `copy`, slicing expressions, `append` growth, `sort.Ints` (module 05).
**Target time:** 20–25 min per problem.

| # | Problem | Difficulty | Target |
|---|---------|-----------|--------|
| 1 | [two-sum](two-sum.md) | Easy | 15 min |
| 2 | [max-subarray](max-subarray.md) | Medium | 25 min |

## Theory you must be able to recite

- A slice is a **header**: pointer, len, cap. Passing it to a function copies the header,
  so element writes are visible to the caller but `append` may not be.
- `s[a:b]` shares the backing array. `append` inside it can overwrite later elements of
  the original — the classic aliasing bug.
- Sub-slice capacity: `s[2:4]` has `cap = cap(s)-2`, which is why `append` there can
  clobber the tail.
- Prefer `make([]int, 0, n)` when the final length is known; it makes append amortised O(1).
- `sort.Ints` / `slices.Sort` mutates in place; say so before you call it on user input.

## Common pitfalls

- Reversing with `append` instead of swapping → O(n²) and a wrong result.
- Deleting while ranging → index skipping. Iterate backwards or build a new slice.
- Using `len` after modifying a slice you are iterating.
- Integer overflow in "max subarray sum" when constraints are `1e9` and `n` is `1e5`:
  the sum can reach `1e14` → use `int64`.

## Review checklist

- [ ] Can explain slice aliasing with a concrete example.
- [ ] Knows Kadane's invariant ("best sum ending here").
- [ ] Always handles the empty input.
- [ ] Re-solved one problem from a blank file.
