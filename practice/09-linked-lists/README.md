# 09 · Linked Lists

**Focus:** pointer manipulation, dummy nodes, nil handling, O(1)-space merging.
**Go APIs:** structs with pointer fields, no generics needed; `*ListNode` is enough.
**Target time:** 15–25 min per problem.

| # | Problem | Difficulty | Target |
|---|---------|-----------|--------|
| 1 | [reverse-list](reverse-list.md) | Easy | 15 min |
| 2 | [merge-two-lists](merge-two-lists.md) | Medium | 25 min |

`list-node.go` provides the shared `ListNode`, `NewList` and `ListToSlice` helpers.

## Theory you must be able to recite

- A linked list is a struct holding a value and a pointer to the next node. The last node's
  `Next` is `nil`.
- **Three-pointer reversal**: `prev`, `cur`, `next`. Save `next` before overwriting
  `cur.Next`, otherwise you lose the rest of the list. That is the whole trick.
- **Dummy node**: allocate a sentinel whose `Next` is the result head. It removes every
  "is the result empty?" special case. This pattern also appears in interval merging and
  tree building.
- Merging two sorted lists reuses nodes; no allocation needed, O(1) extra space. State that
  you are deliberately reusing nodes (some APIs forbid it — then you must copy).
- Recursion is elegant (and O(n) stack); iteration is O(1) space. Know both, prefer
  iteration in an interview unless asked otherwise.
- Testing a list algorithm: convert to a slice, compare. Never compare pointers.

## Common pitfalls

- Losing the tail during reversal (`cur.Next = prev` before saving `next`).
- Not advancing `prev`/`cur` in the right order.
- Returning `cur` instead of `prev` after a reversal loop.
- Forgetting `head == nil`; the loop usually handles it, but the return value must too.
- Infinite loop from creating a cycle — the tests guard against this with a node cap.

## Review checklist

- [ ] Can write the reversal loop on paper in the correct order.
- [ ] Can explain the dummy-node pattern and why it removes branches.
- [ ] Knows when merging copies vs reuses nodes.
- [ ] Re-solved one problem from a blank file.
