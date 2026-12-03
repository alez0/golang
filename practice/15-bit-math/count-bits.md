# Counting Bits

**Module:** 15-bit-math · **Difficulty:** Easy · **Target:** 20 min

## Theory

Produce `popcount(i)` for every `i` in `0..n`. Three levels of answer:

**1. Per-number loop** O(n log n) (or O(n·bits)):

```go
for i := 0; i <= n; i++ {
    c := 0
    for x := i; x != 0; x &= x - 1 { c++ }   // clears the lowest set bit
    out[i] = c
}
```

**2. DP recurrence** O(n):

```
dp[0] = 0
dp[i] = dp[i>>1] + (i & 1)
```

Because `i>>1` is `i` without its least significant bit, and that bit contributes `i&1`.
This is the answer interviewers want: it shows you see the subproblem.

**3. `math/bits.OnesCount(uint(i))`** — hardware popcount, O(n) and fastest in practice.
Mention it as the production answer, but write version 2 because that is the exercise.

The `dp[i>>1] + i&1` recurrence generalises: `dp[i] = dp[i&(i-1)] + 1` (drop the lowest set
bit) is the other common form. Both are O(n); know one cold.

## Task

Implement:

```go
func CountBits(n int) []int
```

- Return a slice of length `n+1` where `out[i]` is the number of set bits in `i`.
- `n < 0` returns an empty slice.
- `n == 0` returns `[]int{0}`.

## Examples

```
CountBits(0)  -> [0]
CountBits(1)  -> [0,1]
CountBits(5)  -> [0,1,1,2,1,2]
CountBits(15) -> [0,1,1,2,1,2,2,3,1,2,2,3,2,3,3,4]
```

## Constraints

- `-10^5 <= n <= 10^5`

## Complexity target

- Time **O(n)**, space **O(n)** for the result.

## Test cases (see `count-bits_test.go`)

| n | expected |
|---|----------|
| -1 | `[]` |
| 0 | `[0]` |
| 1 | `[0,1]` |
| 2 | `[0,1,1]` |
| 5 | `[0,1,1,2,1,2]` |
| 8 | `[0,1,1,2,1,2,2,3,1]` |
| 15 | the 16-element table above |

## Hints

1. `out := make([]int, n+1)`.
2. `for i := 1; i <= n; i++ { out[i] = out[i>>1] + i&1 }`.
3. Precedence in Go: `&` binds tighter than `+`, so `out[i>>1] + i&1` groups as
   `out[i>>1] + (i&1)` and is correct. Still write `out[i>>1] + (i & 1)` — reviewers should
   not have to remember the precedence table to read your code.
4. Alternative recurrence: `out[i] = out[i&(i-1)] + 1`. Same cost, different subproblem.

## Follow-ups

- `popcount(i)` for one 64-bit number, in O(popcount) with `i & (i-1)`.
- Return the total number of set bits across `0..n` without building the slice.
- `dp[i] = dp[i&(i-1)] + 1` — prove it is equivalent.
- Count bits of negative numbers in two's complement (`uint` cast first).
- Gray code sequence: `i ^ (i>>1)` — why does consecutive Gray codes differ by one bit?
