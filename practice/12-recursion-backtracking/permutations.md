# Permutations

**Module:** 12-recursion-backtracking · **Difficulty:** Medium · **Target:** 25 min

## Theory

There are `n!` permutations. Two implementations:

**A. Used-array** (works with duplicates, deterministic):

```go
used := make([]bool, len(nums))
var dfs func()
dfs = func() {
    if len(path) == len(nums) {
        out = append(out, append([]int(nil), path...))
        return
    }
    for i, v := range nums {
        if used[i] { continue }
        used[i] = true
        path = append(path, v)
        dfs()
        path = path[:len(path)-1]
        used[i] = false
    }
}
```

If `nums` is sorted, this emits permutations in lexicographic order. This exercise requires
that order, so sort a **copy** first (never reorder the caller's slice).

**B. In-place swapping** — swap `nums[i]` with `nums[start]`, recurse, swap back. O(1) extra
space besides the path, but the output order is not lexicographic and duplicates need care.

Both are O(n·n!) time because there are n! leaves and copying each costs O(n). The recursion
depth is n.

The `used` array is also the basis for constraint problems: permutations of a string with no
repeated characters, "beautiful arrangement", N-Queens (used columns + diagonals).

## Task

Implement:

```go
func Permutations(nums []int) [][]int
```

- `nums` contains distinct integers, possibly unsorted.
- Return **all** permutations in **lexicographic order** (compare values, not input order).
- Empty input returns `[[]]`.
- Each permutation and the outer slice must be freshly allocated.

## Examples

```
Permutations([1,2,3]) -> [[1,2,3],[1,3,2],[2,1,3],[2,3,1],[3,1,2],[3,2,1]]
Permutations([1])     -> [[1]]
Permutations([])      -> [[]]
Permutations([0,1])   -> [[0,1],[1,0]]
Permutations([3,1,2]) -> same as Permutations([1,2,3])
```

## Constraints

- `0 <= len(nums) <= 8`
- Values distinct, `-10 <= nums[i] <= 10`.

## Complexity target

- Time **O(n·n!)**, space **O(n)** for path/used plus the output.

## Test cases (see `permutations_test.go`)

| nums | expected count | first / last |
|------|----------------|--------------|
| `[1,2,3]` | 6 | `[1,2,3]` / `[3,2,1]` |
| `[1]` | 1 | `[1]` |
| `[]` | 1 | `[]` |
| `[0,1]` | 2 | `[0,1]` / `[1,0]` |
| `[3,1,2]` | 6 | `[1,2,3]` / `[3,2,1]` |
| `[1..7]` | 5040 | count only |

## Hints

1. `sorted := append([]int(nil), nums...); sort.Ints(sorted)`.
2. `used := make([]bool, len(sorted))`.
3. Record when `len(path) == len(sorted)`, copying the path.
4. Unchoose in reverse order of choosing: pop the path, clear `used[i]`.

## Follow-ups

- Permutations **with duplicates** (LeetCode 47): after sorting, skip `i` when
  `used[i-1] == false && nums[i] == nums[i-1]`. Explain why that condition is correct.
- Next permutation in O(1) extra space (the algorithm behind `next_permutation`).
- k-th permutation without generating all of them (factorial number system).
- Permutations of a string.
- N-Queens: which three `used` structures replace the array here?
