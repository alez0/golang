# 14 · Dynamic Programming

**Focus:** stating a recurrence, 1-D DP, unbounded knapsack, LIS.
**Go APIs:** slices as tables, `math.MaxInt`, allocation of `[]int` tables.
**Target time:** 25–35 min per problem.

| # | Problem | Difficulty | Target |
|---|---------|-----------|--------|
| 1 | [coin-change](coin-change.md) | Medium | 30 min |
| 2 | [longest-increasing-subsequence](longest-increasing-subsequence.md) | Medium | 30 min |

## Theory you must be able to recite

Every DP answer has four parts. Write them down before coding:

1. **State** — what does `dp[i]` (or `dp[i][j]`) mean, in one sentence?
2. **Transition** — how does `dp[i]` depend on smaller states?
3. **Base case** — the smallest state, and its value.
4. **Order** — the iteration must compute dependencies before dependents.

Then the two styles:

- **Top-down (memoisation):** recursion + a cache. Write the brute force, add a map/slice.
  Easier to derive, O(n) stack risk.
- **Bottom-up (tabulation):** allocate the table, fill it in dependency order. No stack risk,
  usually faster, and shows you understand the order.

Choosing a sentinel: for "minimum coins" use `math.MaxInt32` (not `math.MaxInt`, to avoid
overflow when adding 1) or `amount+1` (safe because you can never need more than `amount`
coins of value ≥ 1). Prefer `amount+1` — it makes overflow impossible and is a nice thing
to explain.

Space optimisation: if `dp[i]` only depends on `dp[i-1]` and `dp[i-2]`, keep two variables.
Say the original O(n) space first, then optimise.

## Patterns to recognise

| Signal | Pattern |
|--------|---------|
| "minimum/maximum number of …" | unbounded knapsack |
| "number of ways to …" | counting DP |
| "can you partition …" | boolean subset sum |
| "longest … subsequence" | LIS / LCS |
| "edit distance", "align" | 2-D string DP |
| overlapping subproblems in a tree | tree DP |

## Review checklist

- [ ] Can write the four DP parts for each problem without notes.
- [ ] Knows why `amount+1` is a safe sentinel.
- [ ] Can explain the O(n log n) LIS, not just O(n²).
- [ ] Re-solved one problem from a blank file.
