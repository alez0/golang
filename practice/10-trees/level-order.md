# Binary Tree Level Order Traversal

**Module:** 10-trees · **Difficulty:** Medium · **Target:** 25 min

## Theory

Level order is breadth-first search. A queue holds the nodes of the current level. The
critical detail is snapshotting the level size **before** processing it:

```go
q := []*TreeNode{root}
for len(q) > 0 {
    levelSize := len(q)          // nodes on THIS level
    level := make([]int, 0, levelSize)
    for i := 0; i < levelSize; i++ {
        n := q[0]
        q = q[1:]                // dequeue
        level = append(level, n.Val)
        if n.Left != nil  { q = append(q, n.Left) }
        if n.Right != nil { q = append(q, n.Right) }
    }
    out = append(out, level)
}
```

Without `levelSize`, children mix into the current level and you get one flat slice.

`q = q[1:]` is O(1) but keeps the backing array alive; for 10⁵ nodes that is fine, for
long-lived queues implement head indexing. `container/list` avoids the subtlety at the cost
of an allocation per node — mention the trade-off rather than using it blindly.

Complexity: every node enters and leaves the queue once → O(n) time. The queue holds at
most the widest level, O(w) space; the output itself is O(n).

## Task

Implement:

```go
func LevelOrder(root *TreeNode) [][]int
```

- Return the node values level by level, left to right.
- `nil` root returns an empty result (length 0).
- The result must be a fresh slice; do not alias internal state.

## Examples

```
LevelOrder(NewBST(2,1,3))                 -> [[2],[1,3]]
LevelOrder(nil)                           -> []
LevelOrder(NewBST(1,2,3))                 -> [[1],[2],[3]]
LevelOrder(NewBST(10,5,15,3,7,12,20))     -> [[10],[5,15],[3,7,12,20]]
LevelOrder(1 -> left 2 -> left 3)         -> [[1],[2],[3]]
```

## Constraints

- `0 <= node count <= 2000`
- `-1000 <= Val <= 1000`

## Complexity target

- Time **O(n)**, space **O(w)** for the queue, where `w` is the maximum width.

## Test cases (see `level-order_test.go`)

| tree | expected |
|------|----------|
| `nil` | `[]` |
| single node | `[[1]]` |
| `NewBST(2,1,3)` | `[[2],[1,3]]` |
| `NewBST(1,2,3)` | `[[1],[2],[3]]` |
| `NewBST(10,5,15,3,7,12,20)` | `[[10],[5,15],[3,7,12,20]]` |
| left chain of 3 | `[[1],[2],[3]]` |
| perfectly balanced 7 nodes | `[[4],[2,6],[1,3,5,7]]` |

## Hints

1. Guard `root == nil` before building the queue.
2. Snapshot `levelSize := len(q)` at the top of the outer loop.
3. Dequeue with `n := q[0]; q = q[1:]`.
4. Append children only when non-nil.

## Follow-ups

- Bottom-up level order (reverse the level list, not the nodes).
- Zigzag level order: reverse every other level.
- Right-side view: take the last node of each level.
- Maximum width of a binary tree (needs positional indices, not just levels).
- Do it with two slices (`current`, `next`) instead of one queue — which is clearer?
