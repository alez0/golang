# Subarray Sum Equals K

**Module:** 04-maps-sets · **Difficulty:** Medium · **Target:** 25 min

## Theory

This is the problem that teaches **prefix sums + hash map**, a pattern that reappears in
dozens of array questions (count subarrays divisible by k, longest subarray with sum 0,
binary subarrays with sum…).

Define `P[i] = nums[0] + ... + nums[i-1]`, with `P[0] = 0`. A subarray `(j, i]` sums to
`P[i] - P[j]`. We want `P[i] - P[j] == k`, i.e. **`P[j] == P[i] - k`**. So while scanning,
keep a map from each prefix sum seen so far to how many times it occurred, and add
`seen[sum-k]` to the answer at every step.

```go
seen := map[int]int{0: 1} // empty prefix, one way to have sum 0
sum, count := 0, 0
for _, v := range nums {
    sum += v
    count += seen[sum-k]
    seen[sum]++
}
```

Why `{0: 1}`? Because a subarray starting at index 0 corresponds to `P[j] = 0` with
`j = 0`. Forgetting it loses exactly those subarrays.

Why can't you use a sliding window? The array can contain **negatives**, so extending the
window does not monotonically increase the sum. Say that out loud — it is the most common
wrong answer.

## Task

Implement:

```go
func SubarraySum(nums []int, k int) int
```

- Count the number of **contiguous, non-empty** subarrays whose elements sum to exactly `k`.
- Return `0` for an empty slice.

## Examples

```
SubarraySum([1,1,1], 2)                 -> 2   // [1,1] at (0,1) and (1,2)
SubarraySum([1,2,3], 3)                 -> 2   // [3], [1,2]
SubarraySum([1,-1,0], 0)                -> 3   // [1,-1], [0], [1,-1,0]
SubarraySum([0,0,0], 0)                 -> 6
SubarraySum([3,4,7,2,-3,1,4,2], 7)      -> 4
```

## Constraints

- `0 <= len(nums) <= 2*10^4`
- `-1000 <= nums[i] <= 1000`, `-10^7 <= k <= 10^7`

## Complexity target

- Time **O(n)**, space **O(n)**.

## Test cases (see `subarray-sum-k_test.go`)

| nums | k | expected |
|------|---|----------|
| `[1,1,1]` | 2 | 2 |
| `[1,2,3]` | 3 | 2 |
| `[1,-1,0]` | 0 | 3 |
| `[-1,-1,1]` | 0 | 1 |
| `[3,4,7,2,-3,1,4,2]` | 7 | 4 |
| `[0,0,0]` | 0 | 6 |
| `[]` | 5 | 0 |
| `[1]` | 1 | 1 |
| `[1]` | 0 | 0 |

## Hints

1. Seed the map with `0: 1`.
2. Order inside the loop: update `sum`, **count first**, then `seen[sum]++`. Otherwise a
   zero-length subarray (`k == 0`) gets counted.
3. `count += seen[sum-k]` is safe on a missing key — it adds the zero value. Use the plain
   one-result form here and be ready to explain why it is correct.

## Follow-ups

- Return the **longest** such subarray instead of the count. (Store first index per prefix.)
- Count subarrays with sum divisible by `k`: keep `sum % k` as the key. Handle negatives
  with `((sum % k) + k) % k`.
- Binary array, count subarrays summing to `goal` — same pattern with a two-pointer variant.
- Explain why a sliding window fails here with a concrete counterexample.
