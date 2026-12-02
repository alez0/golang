# Number of Islands

**Module:** 13-graphs · **Difficulty:** Medium · **Target:** 25 min

## Theory

A grid of `'1'` (land) and `'0'` (water) is an implicit graph: each land cell is a node,
and orthogonal neighbours are edges. Counting islands = counting connected components.

Algorithm: scan every cell; when you find unvisited land, increment the counter and flood
the whole component (DFS or BFS), marking cells visited. Every cell is touched O(1) times.

The two Go-specific decisions:

1. **Marking.** Either mutate the grid (`grid[r][c] = '0'`) or keep `visited [][]bool`.
   Mutating is O(1) extra space but destroys the caller's data. This exercise forbids
   mutation, so use the visited array (or a copy of the grid) and say why.
2. **DFS vs BFS.** Both are O(V+E). Recursive DFS is shorter but depth can reach
   `rows*cols` — for a 300×300 grid that is 90 000 frames, which Go handles (it grows the
   stack) but is worth flagging. An explicit stack is the safe answer.

Directions:
```go
dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
```

Diagonals do **not** connect — a classic misread of the statement.

## Task

Implement:

```go
func NumIslands(grid [][]byte) int
```

- `'1'` is land, `'0'` is water; any other byte will not appear.
- Islands are 4-directionally connected land cells.
- Return the number of distinct islands.
- **Do not mutate `grid`** (the tests check it).
- Empty grid or empty rows return `0`.

## Examples

```
NumIslands([
  "11110",
  "11010",
  "11000",
  "00000",
]) -> 1

NumIslands([
  "11000",
  "11000",
  "00100",
  "00011",
]) -> 3

NumIslands([["1","0"],["0","1"]]) -> 2   // diagonal does not connect
NumIslands([["0"]])              -> 0
NumIslands([])                   -> 0
```

## Constraints

- `0 <= rows, cols <= 300`
- Cells are `'0'` or `'1'`.
- Input must be unchanged after the call.

## Complexity target

- Time **O(rows·cols)**, space **O(rows·cols)** for visited / the stack.

## Test cases (see `number-of-islands_test.go`)

| grid | expected |
|------|----------|
| one big island | 1 |
| three islands | 3 |
| diagonal cells | 2 |
| single water | 0 |
| single land | 1 |
| empty grid | 0 |
| all land 3×3 | 1 |
| checkerboard 2×2 | 2 |

## Hints

1. `rows, cols := len(grid), len(grid[0])`; guard `rows == 0 || cols == 0`.
2. `visited := make([][]bool, rows)` with one `make([]bool, cols)` per row.
3. Iterative DFS: `stack := [][2]int{{r, c}}`; pop, check bounds/visited/water, mark, push
   the four neighbours. Marking on push is faster; marking on pop is easier to reason about.
4. Count only when you start a new flood from an unvisited land cell.

## Follow-ups

- Max area of an island (return the largest component size).
- Count islands with **8-directional** connectivity — what changes?
- Number of distinct island **shapes** (normalise coordinates before hashing).
- "Surrounded regions": flood from the border instead of from the inside.
- Union-Find version: union each land cell with its right/down neighbour. Compare constants.
