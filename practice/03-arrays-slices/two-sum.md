# Two Sum

**Module:** 03-arrays-slices · **Difficulty:** Easy · **Target:** 15 min

## Theory

The brute force is O(n²): every pair. The interview answer is O(n) with a hash map of
`value -> index`, built on the fly:

```
for i, v := range nums:
    if j, ok := seen[target-v]; ok: return [j, i]
    seen[v] = i
```

The order matters: check the complement **before** inserting the current value, otherwise
an element could pair with itself when `target == 2*v` (e.g. `nums=[3], target=6`).

In Go, `map[int]int` lookups return `(value, ok)`; ignore `ok` and you get a zero index,
which is indistinguishable from a real match at index 0.

Return indices in ascending order — that is what the tests expect, and it is what the
`seen`-first ordering naturally produces.

## Task

Implement:

```go
func TwoSum(nums []int, target int) []int
```

- Return the indices `[i, j]` (`i < j`) such that `nums[i]+nums[j] == target`.
- Exactly zero or one valid pair exists. Return `nil` if there is none.
- Do not use the same element twice.
- Indices must be ascending.

## Examples

```
TwoSum([2,7,11,15], 9)  -> [0,1]
TwoSum([3,2,4], 6)      -> [1,2]
TwoSum([3,3], 6)        -> [0,1]
TwoSum([1,2], 10)       -> nil
```

## Constraints

- `0 <= len(nums) <= 10^4`
- `-10^9 <= nums[i], target <= 10^9`
- No duplicate index pairs.

## Complexity target

- Time **O(n)**, space **O(n)**.

## Test cases (see `two-sum_test.go`)

| nums | target | expected |
|------|--------|----------|
| `[2,7,11,15]` | 9 | `[0,1]` |
| `[3,2,4]` | 6 | `[1,2]` |
| `[3,3]` | 6 | `[0,1]` |
| `[-1,-2,-3,-4,-5]` | -8 | `[2,4]` |
| `[0,4,3,0]` | 0 | `[0,3]` |
| `[1,2]` | 10 | nil |
| `[]` | 5 | nil |
| `[5]` | 10 | nil (must not self-pair) |

## Hints

1. `seen := make(map[int]int, len(nums))`.
2. Inside the loop: `if j, ok := seen[target-v]; ok { return []int{j, i} }`.
3. Then `seen[v] = i`.

## Follow-ups

- What changes if the array is **sorted**? (Two pointers, O(1) space.)
- Return the count of all pairs summing to target (module 04, `subarray-sum-k` is the
  contiguous cousin).
- How would you avoid a hash map and still beat O(n²) without sorting?
