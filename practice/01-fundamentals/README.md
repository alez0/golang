# 01 · Fundamentals

**Focus:** control flow, integer arithmetic, building slices, edge cases.
**Go APIs:** `strconv.Itoa`, `make([]T, 0, n)`, `%` and `/` semantics.
**Target time:** 10–15 min per problem.

| # | Problem | Difficulty | Target |
|---|---------|-----------|--------|
| 1 | [fizzbuzz](fizzbuzz.md) | Easy | 10 min |
| 2 | [reverse-integer](reverse-integer.md) | Easy | 15 min |

## Theory you must be able to recite

- `for` is Go's only loop; `for i := 1; i <= n; i++ {}` and `for i := range n {}` (Go 1.22+).
- `%` keeps the sign of the dividend: `-7 % 3 == -1`. `/` truncates toward zero: `-7 / 2 == -3`.
  Both properties make digit loops work for negative numbers without special cases.
- `make([]string, 0, n)` pre-allocates capacity and avoids repeated `append` growth.
- Prefer returning an empty slice over `nil` when the caller may `json.Marshal` the result.

## Common pitfalls

- Off-by-one on the loop bound (`<=` vs `<`).
- Checking `n%3 == 0` before `n%15 == 0` and never reaching "FizzBuzz".
- Assuming `int` is 32-bit; it is 64-bit on every judge you will meet — but say it out loud.

## Review checklist

- [ ] Can write both solutions with no editor autocomplete.
- [ ] Can name the complexity without pausing.
- [ ] Handled `n <= 0` without a panic.
- [ ] Re-solved one problem from a blank file.
