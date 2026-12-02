# Subsets (Power Set)

**Module:** 12-recursion-backtracking · **Difficulty:** Medium · **Target:** 25 min

## Theory

Every element is either in or out, so there are exactly `2ⁿ` subsets. Two standard
implementations:

**A. Include/exclude recursion** (depth-first over decisions):

```go
var dfs func(i int, path []int)
dfs = func(i int, path []int) {
    if i == len(nums) {
        out = append(out, append([]int(nil), path...))
        return
    }
    dfs(i+1, path)                      // exclude nums[i]
    dfs(i+1, append(path, nums[i]))     // include nums[i]
}
```

This yields `[]`, then `[1]`, `[1,2]`, `[1,2,3]`, `[1,3]`, ... — the order the tests expect.

**B. Start-index backtracking** (the template used in module README):

```go
var dfs func(start int)
dfs = func(start int) {
    out = append(out, append([]int(nil), path...))
    for i := start; i < len(nums); i++ {
        path = append(path, nums[i])
        dfs(i + 1)
        path = path[:len(path)-1]
    }
}
```

Both produce the same order for this problem. The second generalises to combinations and
permutations, so it is the one to memorise.

**The copy is not optional.** Without `append([]int(nil), path...)`, all recorded subsets
share one backing array and end up identical (usually all full-length). This is the single
most common Go-specific bug in backtracking.

Bitmask alternative: for `mask` in `0..2ⁿ-1`, include element `i` when `mask>>i&1 == 1`.
O(n·2ⁿ) too, no recursion, and a nice cross-link to module 15.

## Task

Implement:

```go
func Subsets(nums []int) [][]int
```

- `nums` contains **distinct** integers.
- Return all subsets, in the order above (depth-first, include-as-you-go).
- Each subset and the outer slice must be freshly allocated (no aliasing).
- Empty input returns `[[]]` — one subset, the empty set.

## Examples

```
Subsets([1,2,3]) -> [[], [1], [1,2], [1,2,3], [1,3], [2], [2,3], [3]]
Subsets([0])     -> [[], [0]]
Subsets([])      -> [[]]
Subsets([4,5])   -> [[], [4], [4,5], [5]]
```

## Constraints

- `0 <= len(nums) <= 10`
- Values distinct, `-10 <= nums[i] <= 10`.

## Complexity target

- Time **O(n·2ⁿ)** including output construction, space **O(n)** recursion + output.

## Test cases (see `subsets_test.go`)

| nums | expected (in order) |
|------|---------------------|
| `[1,2,3]` | `[[],[1],[1,2],[1,2,3],[1,3],[2],[2,3],[3]]` |
| `[0]` | `[[],[0]]` |
| `[]` | `[[]]` |
| `[4,5]` | `[[],[4],[4,5],[5]]` |
| `[1..10]` | 1024 subsets (count check) |

## Hints

1. `out := [][]int{}`; `path := []int{}`.
2. Record at the **entry** of `dfs` (that is what produces `[]` first).
3. Copy on record; truncate after recursion.
4. Verify with `len(out) == 1<<len(nums)`.

## Follow-ups

- Subsets **with duplicates** in the input: sort and skip equal siblings
  (`if i > start && nums[i] == nums[i-1] { continue }`). Why does this not miss a subset?
- Subsets of exactly size `k`.
- Subsets whose sum equals a target (prune when the remaining sum is too small).
- Solve it with bitmasks; compare the order to your DFS output.
- Why is the output size itself O(n·2ⁿ)?
