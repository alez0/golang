# Coin Change

**Module:** 14-dynamic-programming · **Difficulty:** Medium · **Target:** 30 min

## Theory

Unbounded knapsack: each coin may be used any number of times, minimise the coin count.

- **State:** `dp[a]` = minimum number of coins that sum to exactly `a`.
- **Transition:** `dp[a] = min over coins c ≤ a of dp[a-c] + 1`.
- **Base:** `dp[0] = 0`; all other entries start at `amount+1` (a sentinel meaning
  "unreachable").
- **Order:** `a` ascending, because `dp[a-c] < a`.

```go
dp := make([]int, amount+1)
for a := 1; a <= amount; a++ { dp[a] = amount + 1 }
for a := 1; a <= amount; a++ {
    for _, c := range coins {
        if c <= a && dp[a-c]+1 < dp[a] {
            dp[a] = dp[a-c] + 1
        }
    }
}
if dp[amount] > amount { return -1 }
return dp[amount]
```

Why `amount+1` and not `math.MaxInt`: `dp[a-c]+1` would overflow at MaxInt, and any valid
solution uses at most `amount` coins (each worth ≥ 1). It is both safe and self-documenting.

Greedy fails: coins `[1,3,4]`, amount 6 → greedy takes `4+1+1` (3 coins), optimal is `3+3`
(2 coins). Be ready with that counterexample.

Complexity: O(amount · len(coins)) time, O(amount) space.

## Task

Implement:

```go
func CoinChange(coins []int, amount int) int
```

- Return the **minimum** number of coins summing to `amount`, or `-1` if impossible.
- `amount == 0` returns `0` (zero coins).
- Coin values are positive; duplicates are allowed and harmless.
- Do not mutate `coins`.

## Examples

```
CoinChange([1,2,5], 11)                  -> 3    (5+5+1)
CoinChange([2], 3)                       -> -1
CoinChange([1], 0)                       -> 0
CoinChange([2,5], 11)                    -> 4    (5+2+2+2)
CoinChange([3], 7)                       -> -1
CoinChange([186,419,83,408], 6249)       -> 20
```

## Constraints

- `1 <= len(coins) <= 12`
- `1 <= coins[i] <= 2^31-1`
- `0 <= amount <= 10^4`

## Complexity target

- Time **O(amount · len(coins))**, space **O(amount)**.

## Test cases (see `coin-change_test.go`)

| coins | amount | expected |
|------|--------|----------|
| `[1,2,5]` | 11 | 3 |
| `[2]` | 3 | -1 |
| `[1]` | 0 | 0 |
| `[2,5]` | 11 | 4 |
| `[3]` | 7 | -1 |
| `[1,3,4]` | 6 | 2 (greedy gives 3) |
| `[186,419,83,408]` | 6249 | 20 |
| `[7]` | 7 | 1 |

## Hints

1. Guard `amount == 0` early — or let the base case handle it.
2. Fill the sentinel **before** the main loops; `make` gives zeros, which would be wrong
   (`dp[7] == 0` would look like "0 coins").
3. Iterate coins inside the amount loop, or amount inside the coin loop — both work for
   unbounded knapsack, but only one works for 0/1 knapsack. Know which.
4. Return `-1` when `dp[amount] > amount`.

## Follow-ups

- Count the **number of ways** (order matters vs order does not — the loop order changes
  the answer; explain why).
- 0/1 knapsack version: each coin usable once. Which loop direction changes?
- Reconstruct one optimal set of coins (store the choice).
- Minimum coins with a bounded supply of each coin (binary splitting or monotone queue).
- Why does greedy fail on `[1,3,4], 6`, and what property would make greedy correct?
