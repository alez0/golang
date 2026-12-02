# 04 · Maps & Sets

**Focus:** frequency counting, membership, prefix sums with a map.
**Go APIs:** `map[K]V`, comma-ok, `delete`, `clear` (Go 1.21+), `map[K]struct{}` sets.
**Target time:** 15–25 min per problem.

| # | Problem | Difficulty | Target |
|---|---------|-----------|--------|
| 1 | [first-unique-char](first-unique-char.md) | Easy | 15 min |
| 2 | [subarray-sum-k](subarray-sum-k.md) | Medium | 25 min |

## Theory you must be able to recite

- `v, ok := m[k]` — the two-result form distinguishes "absent" from "zero value". This is
  the single most common Go interview question about maps.
- Reading a missing key returns the zero value; writing to a nil map panics (`var m map[int]int`
  is nil). Always `make` before writing.
- Iteration order is **randomised**. Anything order-dependent must sort the keys first.
- Keys must be comparable: numbers, strings, pointers, structs of comparables, arrays.
  Slices and maps cannot be keys. Channel/func are comparable but useless as keys.
- The set idiom: `set := map[string]struct{}{}` — zero-size values, membership reads as
  `_, ok := set[k]`.
- `delete(m, k)` on a missing key is a no-op. `clear(m)` empties a map (Go 1.21).
- A map is a pointer-ish header: passing it to a function lets the callee mutate it.

## Patterns

| Need | Structure |
|------|-----------|
| count occurrences | `counts[v]++` |
| first/last occurrence | `idx[v] = i`, overwrite or guard with comma-ok |
| membership | `map[T]struct{}` |
| group by key | `map[string][]T` |
| count subarrays summing to k | `map[prefixSum]count` with `{0:1}` |
| deterministic output | collect keys, `sort.Strings`, emit |

## Review checklist

- [ ] Can explain what `m[k]` returns for a missing key and why `ok` matters.
- [ ] Knows map iteration order is random.
- [ ] Can write the prefix-sum-with-map pattern from memory.
- [ ] Re-solved one problem from a blank file.
