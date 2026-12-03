# Top K Frequent Elements

**Module:** 11-heaps-priority · **Difficulty:** Medium · **Target:** 30 min

## Theory

Two phases:

1. **Count** with `map[int]int` — O(n).
2. **Select the top k.** Three options:
   - sort the distinct values by count: O(d log d) where d is the number of distinct values;
   - min-heap of size k over `(count, value)`: O(d log k);
   - bucket sort by count: O(d + n) — counts are bounded by n, so you can index buckets by
     frequency. This is the optimal answer and a nice thing to mention.

For the heap version you need a heap element carrying both fields:

```go
type entry struct {
    val   int
    count int
}
```

`Less` compares `count` (min-heap), with a tie-break so the output is deterministic.

Ordering: this exercise fixes **count descending, then value ascending**, so there is
exactly one correct slice. In a real interview, ask whether order matters — often any order
is accepted, and stating that assumption shows judgment.

Go detail: map iteration order is random, so without an explicit tie-break your output is
not reproducible. That is a real bug in tests and in cached results.

## Task

Implement:

```go
func TopKFrequent(nums []int, k int) []int
```

- Return the `k` most frequent values.
- Order: frequency descending; ties broken by **smaller value first**.
- `1 <= k <= number of distinct values`.
- Must not mutate `nums`.

## Examples

```
TopKFrequent([1,1,1,2,2,3], 2)   -> [1,2]
TopKFrequent([1], 1)             -> [1]
TopKFrequent([4,4,5,5,6], 2)     -> [4,5]
TopKFrequent([1,2,3], 3)         -> [1,2,3]
TopKFrequent([-1,-1,2,2,3], 2)   -> [-1,2]
```

## Constraints

- `1 <= len(nums) <= 10^5`
- `-10^4 <= nums[i] <= 10^4`
- `k` is valid.

## Complexity target

- **O(n log k)** with the heap, or **O(n)** with bucket sort.

## Test cases (see `top-k-frequent_test.go`)

| nums | k | expected |
|------|---|----------|
| `[1,1,1,2,2,3]` | 2 | `[1,2]` |
| `[1]` | 1 | `[1]` |
| `[4,4,5,5,6]` | 2 | `[4,5]` |
| `[1,2,3]` | 3 | `[1,2,3]` |
| `[-1,-1,2,2,3]` | 2 | `[-1,2]` |
| `[1,1,2,2]` | 1 | `[1]` |
| `[5,5,5,1,1,2]` | 1 | `[5]` |

## Hints

1. `counts := map[int]int{}`; `for _, v := range nums { counts[v]++ }`.
2. Seed the heap with the first `k` distinct entries, then push/pop for the rest.
3. Sort-based shortcut that still passes: build an `[]int` of distinct values and
   `sort.Slice` by `(count desc, value asc)`, then take `k`. Know why it is O(d log d).
4. Bucket version: `buckets := make([][]int, len(nums)+1)`, index by count, walk from high
   to low, sort each bucket ascending for the tie-break.

## Follow-ups

- Sort by frequency **ascending**, ties by larger value first — how does the comparator change?
- Return the values with frequency above a threshold without sorting.
- Top K frequent **words** with a lexicographic tie-break (LeetCode 692).
- Stream of values: which structure supports "top k so far" cheaply?
- Why is bucket sort O(n) here but not in general?
