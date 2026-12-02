# Binary Search

**Module:** 05-sorting-searching · **Difficulty:** Easy · **Target:** 15 min

## Theory

Binary search is less about the code and more about the invariant. With the closed-interval
form the invariant is: *if `target` exists, it is inside `[lo, hi]`*.

```go
lo, hi := 0, len(nums)-1
for lo <= hi {
    mid := lo + (hi-lo)/2
    switch {
    case nums[mid] == target:
        return mid
    case nums[mid] < target:
        lo = mid + 1   // discard mid and everything left
    default:
        hi = mid - 1   // discard mid and everything right
    }
}
return -1
```

Termination: each iteration strictly shrinks `hi-lo`, so the loop ends. The off-by-one
danger is using `lo = mid` or `hi = mid` in this form — that can loop forever when
`hi == lo+1`.

The half-open `[lo, hi)` form (`for lo < hi`, `hi = mid`) is what `sort.Search` uses.
Know both; use one.

## Task

Implement:

```go
func BinarySearch(nums []int, target int) int
```

- `nums` is sorted ascending, values may repeat.
- Return **any** index `i` with `nums[i] == target`, or `-1` if absent.
- Empty slice returns `-1`.
- Must be **O(log n)** — a linear scan is not accepted.

## Examples

```
BinarySearch([1,3,5,7,9,11], 7) -> 3
BinarySearch([1], 1)            -> 0
BinarySearch([1], 0)            -> -1
BinarySearch([1,3,5], 4)        -> -1
BinarySearch([], 5)             -> -1
BinarySearch([1,2,2,2,3], 2)    -> 1, 2 or 3
```

## Constraints

- `0 <= len(nums) <= 10^5`
- `nums` sorted non-decreasing.
- `-10^9 <= nums[i], target <= 10^9`

## Complexity target

- Time **O(log n)**, space **O(1)**.

## Test cases (see `binary-search_test.go`)

| nums | target | expected |
|------|--------|----------|
| `[1,3,5,7,9,11]` | 7 | 3 |
| `[1,3,5,7,9,11]` | 1 | 0 |
| `[1,3,5,7,9,11]` | 11 | 5 |
| `[1,3,5,7,9,11]` | 4 | -1 |
| `[]` | 5 | -1 |
| `[1]` | 0 | -1 |
| `[1,2,3,4,5]` | 5 | 4 |
| `[-5,-3,-1]` | -3 | 1 |
| `[1,2,2,2,3]` | 2 | index in {1,2,3} |

## Hints

1. Compute `mid` **inside** the loop.
2. Return immediately on a hit; you do not need to find the first or last occurrence here.
3. Test the loop on a two-element slice by hand: `[1,2]`, target 2 and target 0.

## Follow-ups

- First and last occurrence of a target (lower/upper bound) — the version HackerRank
  actually asks for.
- Search in a rotated sorted array.
- "Minimum capacity to ship within D days" — binary search on the **answer**, not the array.
- Rewrite it with `sort.Search`; what exactly does the predicate express?
