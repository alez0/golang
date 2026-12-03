# FizzBuzz

**Module:** 01-fundamentals · **Difficulty:** Easy · **Target:** 10 min

## Theory

FizzBuzz exists to prove you can write a loop and branch on divisibility. The only
real content is **ordering**: 15 is divisible by both 3 and 5, so the combined case has
to be checked first (or computed separately).

Two implementation shapes are worth knowing:

1. **Branch on the remainder** — check `i%15`, then `i%3`, then `i%5`.
2. **Build a string** — append `"Fizz"` if `i%3 == 0`, `"Buzz"` if `i%5 == 0`, and fall
   back to the number if the string is empty. This generalises to any set of rules and
   is the version interviewers like because it has one failure mode instead of three.

Converting an `int` to its decimal form: `strconv.Itoa(i)` (faster than `fmt.Sprintf`).

## Task

Implement:

```go
func FizzBuzz(n int) []string
```

Return the values for `1..n` inclusive as strings:

- divisible by 3 and 5 → `"FizzBuzz"`
- divisible by 3 → `"Fizz"`
- divisible by 5 → `"Buzz"`
- otherwise → the decimal representation of the number

`n <= 0` returns an empty (non-nil is preferred) slice.

## Examples

```
FizzBuzz(5)  -> ["1" "2" "Fizz" "4" "Buzz"]
FizzBuzz(15) -> ["1" "2" "Fizz" "4" "Buzz" "Fizz" "7" "8" "Fizz" "Buzz"
                 "11" "Fizz" "13" "14" "FizzBuzz"]
FizzBuzz(0)  -> []
```

## Constraints

- `-10^6 <= n <= 10^6`
- Must not panic on any input in range.

## Complexity target

- Time **O(n)**, space **O(n)** for the result.

## Test cases (see `fizzbuzz_test.go`)

| n | expected length | notable elements |
|---|-----------------|------------------|
| 0 | 0 | — |
| 1 | 1 | `"1"` |
| 5 | 5 | index 2 = `"Fizz"`, index 4 = `"Buzz"` |
| 15 | 15 | last = `"FizzBuzz"` |
| -3 | 0 | no panic |

## Hints

1. `out := make([]string, 0, n)` then `append` inside the loop.
2. Test `i%15 == 0` first, or build the word and only fall back to `Itoa` when it is empty.
3. Shrink the branch: `fizz := i%3 == 0`, `buzz := i%5 == 0`, then a 4-way `switch`
   on `(fizz, buzz)` is not allowed in Go — use `switch { case fizz && buzz: ... }`.

## Follow-ups

- Print to `os.Stdout` instead of returning a slice; what changes about complexity?
- Accept a list of divisor/word rules (`[]struct{Div int; Word string}`) and generalise.
