# 10 · Trees

**Focus:** recursion over pointers, BST invariants, breadth-first traversal.
**Go APIs:** recursive functions, slices as queues, `container/list` as an alternative queue.
**Target time:** 20–30 min per problem.

| # | Problem | Difficulty | Target |
|---|---------|-----------|--------|
| 1 | [bst-validate](bst-validate.md) | Medium | 25 min |
| 2 | [level-order](level-order.md) | Medium | 25 min |

`tree-node.go` provides `TreeNode`, `Insert` and `NewBST`.

## Theory you must be able to recite

- **BST invariant (full version):** for every node, all values in its left subtree are
  `< node.Val` and all values in its right subtree are `> node.Val`. Comparing only with
  the immediate parent is **wrong** — that is the trap in `bst-validate`.
- Traversals:
  - preorder: node, left, right
  - inorder: left, node, right — **sorted order for a valid BST**
  - postorder: left, right, node
  - level order: BFS with a queue
- Recursion depth equals tree height. A degenerate (linked-list-shaped) tree of 10⁵ nodes
  will overflow the goroutine stack (Go grows it to 1 GB, so it usually survives — but say
  the risk out loud).
- "Level by level" requires knowing the queue length at the start of each level:
  `for i := 0; i < len(q); i++ { ... }`. Without the snapshot, levels blur together.
- A tree is not a graph problem, but the DFS/BFS code is identical. Module 13 reuses it.

## Common pitfalls

- Validating a BST with `left.Val < node.Val && node.Val < right.Val` only.
- Appending to the queue while iterating it with `range` — the range length is fixed at
  loop start, so it actually works, but be intentional; prefer an explicit index loop.
- Returning `nil` vs empty slice in `[][]int` (tests check length, not nil-ness, but be
  consistent).
- Forgetting `nil` checks before dereferencing.

## Review checklist

- [ ] Can write all four traversals from memory.
- [ ] Can explain the min/max bounds of the BST property.
- [ ] Knows why BFS needs a per-level length snapshot.
- [ ] Re-solved one problem from a blank file.
