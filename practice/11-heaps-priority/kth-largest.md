# Kth Largest Element

**Module:** 11-heaps-priority · **Difficulty:** Medium · **Target:** 25 min

## Theory

Three solutions, and the interview is about choosing between them:

| Approach | Time | Space | Note |
|----------|------|-------|------|
| sort, take `n-k` | O(n log n) | O(1)–O(n) | one line, mutate the input |
| min-heap of size k | O(n log k) | O(k) | best when k ≪ n or data streams |
| quickselect | O(n) average, O(n²) worst | O(1) | strong answer, harder to get right |

The heap version: push the first `k` values, then for each remaining value, if it is larger
than the heap root, replace the root (`heap.Pop` + `heap.Push`). At the end the root is the
k-th largest, because the heap holds exactly the k largest values and its root is the
smallest of those.

Why a **min**-heap for the **largest** elements: the root must be the weakest survivor, the
one you evict. If you used a max-heap you would be evicting the largest, which is exactly
backwards.

Go detail: `heap.Pop` returns `any`; assert it (`.(int)`). Do not call `h.Pop()` directly —
that skips the sift-down and corrupts the heap.

## Task

Implement:

```go
func KthLargest(nums []int, k int) int
```

- Return the k-th largest value in `nums` (1-indexed; `k == 1` is the maximum).
- Duplicates count: in `[7,7,7]`, the 2nd largest is `7`.
- You may assume `1 <= k <= len(nums)`.
- Do not mutate the caller's slice.

## Examples

```
KthLargest([3,2,1,5,6,4], 2)          -> 5
KthLargest([3,2,3,1,2,4,5,5,6], 4)    -> 4
KthLargest([1], 1)                    -> 1
KthLargest([7,7,7], 2)                -> 7
KthLargest([2,1], 2)                  -> 1
```

## Constraints

- `1 <= k <= len(nums) <= 10^5`
- `-10^4 <= nums[i] <= 10^4`

## Complexity target

- Time **O(n log k)**, space **O(k)** with the heap approach.

## Test cases (see `kth-largest_test.go`)

| nums | k | expected |
|------|---|----------|
| `[3,2,1,5,6,4]` | 2 | 5 |
| `[3,2,3,1,2,4,5,5,6]` | 4 | 4 |
| `[1]` | 1 | 1 |
| `[2,1]` | 2 | 1 |
| `[2,1]` | 1 | 2 |
| `[7,7,7]` | 2 | 7 |
| `[-1,-2,-3]` | 1 | -1 |
| `[5,4,3,2,1]` | 5 | 1 |

## Hints

1. Copy: `h := IntMinHeap(append([]int(nil), nums[:k]...))`, then `heap.Init(&h)`.
2. Loop over `nums[k:]`: `if v > h[0] { h[0] = v; heap.Fix(&h, 0) }` is the efficient
   variant (one sift-down instead of pop+push).
3. Return `h[0]`.
4. Write the `heap.Fix` version **and** the pop+push version; know why they are equivalent.

## Follow-ups

- Streaming version: `KthLargest` struct with `Add(v int) int` (LeetCode 703).
- k-th smallest; what changes about the heap?
- Quickselect with a random pivot; why is the expected time O(n)?
- Find the k closest points to the origin — what is the ordering key?
- Median from a data stream: two heaps, balanced sizes. Which is a max-heap and why?
