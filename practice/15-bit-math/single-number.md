# Single Number

**Module:** 15-bit-math · **Difficulty:** Easy · **Target:** 15 min

## Theory

Every element appears twice except one. XOR has exactly the property needed:

- `x ^ x == 0` — pairs cancel.
- `x ^ 0 == x` — the survivor remains.
- XOR is commutative and associative, so order does not matter.

Fold the whole slice: `ans ^= v`. The result is the unique element. O(n) time, O(1) space,
no map, no sorting.

Alternatives and why they are worse:

| Approach | Time | Space | Downside |
|----------|------|-------|----------|
| map of counts | O(n) | O(n) | allocation, slower |
| sort then scan pairs | O(n log n) | O(1)–O(n) | mutates / slower |
| sum of set minus 2×sum of distinct | O(n) | O(n) | needs a set, overflow risk |
| XOR fold | O(n) | O(1) | the answer |

The follow-up "every element appears three times except one" needs bit counting per
position (`count % 3`), not XOR — mention that you know the boundary of the trick.

## Task

Implement:

```go
func SingleNumber(nums []int) int
```

- Every value appears exactly twice except one, which appears once.
- Return that value.
- Must be O(n) time and O(1) extra space.

## Examples

```
SingleNumber([2,2,1])       -> 1
SingleNumber([4,1,2,1,2])   -> 4
SingleNumber([1])           -> 1
SingleNumber([-1,-1,-2])    -> -2
SingleNumber([0,0,5])       -> 5
```

## Constraints

- `1 <= len(nums) <= 3*10^4` (always odd)
- `-3*10^4 <= nums[i] <= 3*10^4`

## Complexity target

- Time **O(n)**, space **O(1)**.

## Test cases (see `single-number_test.go`)

| nums | expected |
|------|----------|
| `[2,2,1]` | 1 |
| `[4,1,2,1,2]` | 4 |
| `[1]` | 1 |
| `[-1,-1,-2]` | -2 |
| `[0,0,5]` | 5 |
| `[7,3,7]` | 3 |
| `[1,2,3,2,1]` | 3 |

## Hints

1. `ans := 0`.
2. `for _, v := range nums { ans ^= v }`.
3. Return `ans` — no special case for length 1 needed.

## Follow-ups

- Two numbers appear once, all others twice. (XOR everything, split by a set bit, XOR each
  group.)
- Every number appears three times except one.
- Every number appears twice except two (same as above).
- Find the missing number in `0..n` (XOR with the index).
- Why does the sum-based method risk overflow while XOR does not?
