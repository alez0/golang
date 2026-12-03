# Longest Increasing Subsequence

**Module:** 14-dynamic-programming · **Difficulty:** Medium · **Target:** 30 min

## Theory

**O(n²) DP** — the version to derive first:

- **State:** `dp[i]` = length of the longest strictly increasing subsequence **ending at i**.
- **Transition:** `dp[i] = 1 + max(dp[j])` over all `j < i` with `nums[j] < nums[i]`.
- **Base:** every `dp[i] = 1`.
- **Answer:** `max(dp)`, not `dp[n-1]` — the best subsequence can end anywhere. Forgetting
  this is the most common bug.

**O(n log n) patience** — the version that earns the senior signal:

Maintain `tails`, where `tails[k]` is the smallest possible tail value of an increasing
subsequence of length `k+1`. For each value, binary-search for the first element `>= v`
(`sort.SearchInts`) and replace it; if none, append. `len(tails)` is the answer.

Important nuance: `tails` is **not itself a valid subsequence** (it can contain values in
positions that do not respect the original order). It only encodes lengths. Say that — it is
the classic follow-up question.

Strictly increasing vs non-decreasing: `sort.SearchInts` finds the first `>= v`, which
implements *strict*. For non-decreasing, search for `v+1` / use `sort.Search` with `> v`.

## Task

Implement:

```go
func LengthOfLIS(nums []int) int
```

- Return the length of the longest **strictly increasing** subsequence.
- A subsequence preserves relative order but need not be contiguous.
- Empty input returns `0`.

## Examples

```
LengthOfLIS([10,9,2,5,3,7,101,18]) -> 4    // 2,3,7,101 (or 2,3,7,18)
LengthOfLIS([0,1,0,3,2,3])         -> 4    // 0,1,2,3
LengthOfLIS([7,7,7])               -> 1    // strictly increasing
LengthOfLIS([5,4,3,2,1])           -> 1
LengthOfLIS([])                    -> 0
LengthOfLIS([1])                   -> 1
```

## Constraints

- `0 <= len(nums) <= 2500` for the O(n²) target; up to `10^5` in the follow-up.
- `-10^4 <= nums[i] <= 10^4`

## Complexity target

- Time **O(n²)**, space **O(n)** first; then **O(n log n)** with `sort.SearchInts`.

## Test cases (see `longest-increasing-subsequence_test.go`)

| nums | expected |
|------|----------|
| `[10,9,2,5,3,7,101,18]` | 4 |
| `[0,1,0,3,2,3]` | 4 |
| `[7,7,7]` | 1 |
| `[5,4,3,2,1]` | 1 |
| `[]` | 0 |
| `[1]` | 1 |
| `[1,2,3,4,5]` | 5 |
| `[2,2,2,3]` | 2 |

## Hints

1. O(n²): two nested loops, `dp[i] = 1` default, inner `j < i`.
2. Remember the answer is the maximum over `dp`, computed during the loop.
3. O(n log n): `pos := sort.SearchInts(tails, v)`; if `pos == len(tails)` append, else
   `tails[pos] = v`.
4. Trace `[10,9,2,5,3,7,101,18]` by hand and watch `tails` evolve:
   `10 → 9 → 2 → 2,5 → 2,3 → 2,3,7 → 2,3,7,101 → 2,3,7,18`.

## Follow-ups

- Longest **non-decreasing** subsequence; which comparison changes?
- Reconstruct one actual LIS (store predecessors or indices).
- Number of longest increasing subsequences.
- Longest increasing subsequence in a 2-D "Russian doll" setting (sort + LIS).
- Patience sorting for longest decreasing subsequence.
- Why is `len(tails)` the answer while `tails` itself may not be a subsequence?
