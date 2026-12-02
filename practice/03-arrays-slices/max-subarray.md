# Maximum Subarray

**Module:** 03-arrays-slices · **Difficulty:** Medium · **Target:** 25 min

## Theory

Kadane's algorithm is the canonical O(n) answer. Keep two variables:

- `best` — best sum of a subarray ending **at** the current index.
- `ans` — best sum seen anywhere so far.

Transition: `best = max(v, best+v)` and `ans = max(ans, best)`. The invariant is the whole
proof: every subarray ending at `i` is either `nums[i]` alone or the best subarray ending
at `i-1` extended by `nums[i]`.

Two details interviewers listen for:

1. **All-negative input** must return the largest element, not 0. Initialise `best` and
   `ans` to `nums[0]`, not 0.
2. **Overflow**: if `nums[i]` can be `1e9` and `len` up to `1e5`, the sum reaches `1e14`
   and overflows 32-bit ints. `int` is 64-bit on modern judges, but say the number out loud.

Divide and conquer gives O(n log n) and is the "what if you must parallelise?" follow-up.

## Task

Implement:

```go
func MaxSubarray(nums []int) int
```

- Return the largest sum of any **non-empty** contiguous subarray.
- The subarray must contain at least one element.
- Empty input returns `0` (defensive; the spec says non-empty).

## Examples

```
MaxSubarray([-2,1,-3,4,-1,2,1,-5,4]) -> 6   // [4,-1,2,1]
MaxSubarray([1])                     -> 1
MaxSubarray([-1])                    -> -1
MaxSubarray([-2,-3,-1])              -> -1
MaxSubarray([5,-2,3])                -> 6
MaxSubarray([])                      -> 0
```

## Constraints

- `0 <= len(nums) <= 10^5`
- `-10^9 <= nums[i] <= 10^9`

## Complexity target

- Time **O(n)**, space **O(1)**.

## Test cases (see `max-subarray_test.go`)

| nums | expected |
|------|----------|
| `[-2,1,-3,4,-1,2,1,-5,4]` | 6 |
| `[1]` | 1 |
| `[-1]` | -1 |
| `[-2,-3,-1]` | -1 |
| `[5,-2,3]` | 6 |
| `[1,2,3]` | 6 |
| `[-2,1]` | 1 |
| `[]` | 0 |

## Hints

1. Guard `if len(nums) == 0 { return 0 }`.
2. `best, ans := nums[0], nums[0]`.
3. Loop from index 1: `best = max(nums[i], best+nums[i])`, then `ans = max(ans, best)`.
4. `max` for ints is built in since Go 1.21; no helper needed (but writing one is fine).

## Follow-ups

- Also return the start and end indices of the winning subarray.
- Maximum **product** subarray — why does Kadane need to track a minimum as well?
- Maximum subarray with at most one deletion.
- Circular subarray variant (prefix sums + total-sum trick).
