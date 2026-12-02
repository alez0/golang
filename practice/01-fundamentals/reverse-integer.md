# Reverse Integer

**Module:** 01-fundamentals · **Difficulty:** Easy · **Target:** 15 min

## Theory

Extracting digits uses `n % 10` (last digit) and `n / 10` (shift right in base 10).
In Go both operators keep the sign of the dividend, so a negative input automatically
yields a negative output — no `abs`/sign juggling needed. That is a Go-specific fact
worth stating out loud in an interview.

Overflow is the actual interview content. LeetCode's version returns `0` on 32-bit
overflow. In a general coding test, the safe habit is: accumulate in `int64`, then
check the value against `math.MaxInt32`/`math.MinInt32` before converting.

Two loops worth knowing:

```go
rev := 0
for n != 0 {
    rev = rev*10 + n%10
    n /= 10
}
```

Trailing zeros disappear automatically (`120 -> 21`, `12` in the next step).

## Task

Implement:

```go
func ReverseInt(n int) int
```

- Reverse the decimal digits of `n`.
- Preserve the sign: `-123 -> -321`.
- Drop leading zeros created by the reversal: `120 -> 21`, `-120 -> -21`.
- `0 -> 0`.
- Assume the reversed value fits in a 64-bit `int` for this problem (no overflow handling
  required here; it is a follow-up).

## Examples

```
ReverseInt(123)        -> 321
ReverseInt(-123)       -> -321
ReverseInt(120)        -> 21
ReverseInt(-120)       -> -21
ReverseInt(7)          -> 7
ReverseInt(0)          -> 0
ReverseInt(1463847412) -> 2147483641
```

## Constraints

- Fits in `int64`; no leading-zero strings involved.
- Do not convert through `string`/`strconv` for the main solution (learn the arithmetic).

## Complexity target

- Time **O(d)** where `d` is the digit count (~10 for `int64`), space **O(1)**.

## Test cases (see `reverse-integer_test.go`)

| n | expected |
|---|----------|
| 0 | 0 |
| 7 | 7 |
| 123 | 321 |
| -123 | -321 |
| 120 | 21 |
| -120 | -21 |
| 1000 | 1 |
| 1463847412 | 2147483641 |
| -1463847412 | -2147483641 |

## Hints

1. Loop while `n != 0`; a `for n > 0` loop silently returns `0` for negatives.
2. Multiply-then-add: `rev = rev*10 + n%10`.
3. Sanity check `-120`: `-120 % 10 == 0`, then `-120 / 10 == -12`; next digit `-2`,
   so `rev` becomes `0*10 + 0 = 0`, then `0*10 + (-2) = -2`, then `-21`. Correct sign,
   correct trailing-zero removal.

## Follow-ups

- Return `0` on 32-bit overflow (LeetCode 7). Which check comes before or after the multiply?
- Solve it by reversing the string; what does that cost, and where does it break?
- What about `n == math.MinInt64`?
