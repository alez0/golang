# Validate Binary Search Tree

**Module:** 10-trees · **Difficulty:** Medium · **Target:** 25 min

## Theory

The naive check — "left child smaller, right child bigger, recurse" — is wrong. Consider:

```
        10
       /  \
      5    15
          /
         6
```

Every parent-child comparison holds (6 < 15), but 6 sits in the right subtree of 10 and is
therefore invalid. The property is about **entire subtrees**, not parents.

Correct approach: carry the allowed **open interval** down the recursion.

```go
func valid(n *TreeNode, lo, hi *int) bool {
    if n == nil { return true }
    if lo != nil && n.Val <= *lo { return false }
    if hi != nil && n.Val >= *hi { return false }
    return valid(n.Left, lo, &n.Val) && valid(n.Right, &n.Val, hi)
}
```

Bounds are exclusive because a BST has no duplicates (this problem's definition). If
duplicates are allowed on one side, flip `<=` to `<` on that side and state the assumption.

Alternative that avoids `*int`: inorder traversal must be strictly increasing. Track the
previous value and compare. Both are O(n); the bounds version is easier to explain.

## Task

Implement:

```go
func IsValidBST(root *TreeNode) bool
```

- Return `true` iff the tree satisfies the strict BST property everywhere.
- `nil` is a valid BST.
- Duplicates are **not** allowed (a node equal to an ancestor's value is invalid).

## Examples

```
IsValidBST(NewBST(2,1,3))       -> true
IsValidBST(nil)                 -> true
IsValidBST(NewBST(5,1,4))       -> true
IsValidBST(tree with 4 -> [3,6] under a root of 5) -> false
IsValidBST(NewBST(2,2,1))       -> false   (duplicate)
IsValidBST(10 with right 15, 15.left 6)     -> false
```

## Constraints

- `0 <= node count <= 10^4`
- `-2^31 <= Val <= 2^31-1`

## Complexity target

- Time **O(n)**, space **O(h)** for the recursion.

## Test cases (see `bst-validate_test.go`)

| tree | expected |
|------|----------|
| `nil` | true |
| `NewBST(2,1,3)` | true |
| `NewBST(5,1,4)` | true |
| `10 -> left 5, right 15, 15.left 6` | false |
| manual `5 -> left 1, right 4` with `4.left 3, 4.right 6` | false |
| `1 -> left 1` | false |
| `NewBST(10,5,15,3,7,12,20)` | true |
| `3 -> left 1, right 5` with `5.left 4, 5.right 6` | true |

## Hints

1. Write a helper `valid(n *TreeNode, lo, hi *int) bool`.
2. Compare `n.Val <= *lo` and `n.Val >= *hi` when the bound is non-nil.
3. When descending left, the upper bound becomes `&n.Val` and the lower bound is inherited.
4. Do not test the root's children directly; test every node against the inherited bounds.

## Follow-ups

- Inorder version: why does it need a "previous" pointer, and why is a sentinel value
  risky?
- Allow duplicates on the right only — which comparison changes?
- Validate in O(1) space with Morris traversal.
- Recover a BST with exactly two swapped nodes (LeetCode 99).
