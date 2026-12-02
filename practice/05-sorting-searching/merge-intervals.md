# Merge Intervals

**Module:** 05-sorting-searching · **Difficulty:** Medium · **Target:** 25 min

## Theory

Overlapping intervals cannot be merged reliably until they are ordered, because an
interval early in the input can swallow one far later. So the algorithm is always:
**sort by start, then sweep**.

Sweep invariant: the last interval in the output is the merged form of everything seen so
far. For each next interval `[s, e]`:

- if `s <= last[1]` they overlap (or touch) → `last[1] = max(last[1], e)`;
- otherwise push `[s, e]` as a new interval.

`max` on the end matters: `[1,10]` followed by `[2,3]` must stay `[1,10]`, not shrink to
`[1,3]`. That bug is the classic failure of this problem.

Sorting: `sort.Slice` with `in[i][0] < in[j][0]`. If starts tie, order does not matter for
the result, but a stable sort keeps things predictable.

Complexity: O(n log n) time, O(n) space for the result. You cannot beat the sort without
extra assumptions.

## Task

Implement:

```go
func MergeIntervals(in [][2]int) [][2]int
```

- Input is **unsorted**. Each element is `[start, end]` with `start <= end`.
- Merge all overlapping **and touching** intervals (`[1,3]` and `[3,5]` merge).
- Return the merged intervals sorted by start.
- Empty input returns an empty (length 0) slice.
- Do not mutate `in` — the caller's data must stay intact.

## Examples

```
MergeIntervals([[1,3],[2,6],[8,10],[15,18]]) -> [[1,6],[8,10],[15,18]]
MergeIntervals([[1,4],[4,5]])                -> [[1,5]]
MergeIntervals([[1,10],[2,3]])               -> [[1,10]]
MergeIntervals([[5,7],[1,3]])                -> [[1,3],[5,7]]
MergeIntervals([[1,2],[3,4]])                -> [[1,2],[3,4]]
MergeIntervals([])                           -> []
```

## Constraints

- `0 <= len(in) <= 10^4`
- `-10^6 <= start <= end <= 10^6`

## Complexity target

- Time **O(n log n)**, space **O(n)**.

## Test cases (see `merge-intervals_test.go`)

| input | expected |
|-------|----------|
| `[[1,3],[2,6],[8,10],[15,18]]` | `[[1,6],[8,10],[15,18]]` |
| `[[1,4],[4,5]]` | `[[1,5]]` |
| `[[1,2]]` | `[[1,2]]` |
| `[[5,7],[1,3]]` | `[[1,3],[5,7]]` |
| `[[1,10],[2,3]]` | `[[1,10]]` |
| `[[1,2],[3,4]]` | `[[1,2],[3,4]]` |
| `[]` | `[]` |
| `[[1,4],[0,2],[3,5]]` | `[[0,5]]` |

## Hints

1. Copy the input (`out := make([][2]int, 0, len(in))` after sorting a **copy**) so the
   caller's slice is untouched.
2. `sort.Slice(sorted, func(i, j int) bool { return sorted[i][0] < sorted[j][0] })`.
3. Append the first interval, then either extend the last or append a new one.
4. Remember `max` for the end value.

## Follow-ups

- Insert one interval into an already-merged list in O(n) (LeetCode 57).
- Count the minimum number of meeting rooms needed (module 11: min-heap of end times).
- Merge with a fixed maximum gap: intervals closer than `d` also merge.
- Find all intersections of two interval lists.
