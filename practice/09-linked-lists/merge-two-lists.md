# Merge Two Sorted Lists

**Module:** 09-linked-lists · **Difficulty:** Medium · **Target:** 25 min

## Theory

Merging is the merge step of merge sort, applied to pointers. The dummy node is what makes
the code short:

```go
dummy := &ListNode{}
tail := dummy
for a != nil && b != nil {
    if a.Val <= b.Val {
        tail.Next = a
        a = a.Next
    } else {
        tail.Next = b
        b = b.Next
    }
    tail = tail.Next
}
if a != nil { tail.Next = a } else { tail.Next = b }
return dummy.Next
```

Three things to be able to defend:

- **`<=` vs `<`**: with `<=`, ties take from the first list, which keeps the merge stable.
  Say that word — it is what the interviewer is listening for.
- **Tail splicing**: when one list runs out, the remainder is already sorted and linked, so
  you attach it in O(1) instead of copying node by node.
- **Node reuse**: the result shares nodes with the inputs. That is O(1) extra space, but it
  mutates the inputs' `Next` pointers. If the API forbids that, allocate copies and say so.

Recursion is 4 lines (`if a.Val < b.Val { a.Next = merge(a.Next, b); return a }`) but uses
O(n) stack. Know it for the follow-up.

## Task

Implement:

```go
func MergeTwoLists(a, b *ListNode) *ListNode
```

- Both inputs are sorted ascending.
- Return one sorted list containing all nodes.
- Either input may be `nil`.
- Reuse nodes (do not allocate new ones).

## Examples

```
MergeTwoLists(1->2->4, 1->3->4) -> 1->1->2->3->4->4
MergeTwoLists(nil, nil)         -> nil
MergeTwoLists(nil, 0)           -> 0
MergeTwoLists(1->2, 3->4)       -> 1->2->3->4
MergeTwoLists(5, 1)             -> 1->5
```

## Constraints

- `0 <= len(a)+len(b) <= 5000`
- Both inputs sorted non-decreasing.

## Complexity target

- Time **O(n+m)**, space **O(1)** extra.

## Test cases (see `merge-two-lists_test.go`)

| a | b | expected |
|---|---|----------|
| `1,2,4` | `1,3,4` | `1,1,2,3,4,4` |
| `nil` | `nil` | `nil` |
| `nil` | `0` | `0` |
| `1,2` | `3,4` | `1,2,3,4` |
| `5` | `1` | `1,5` |
| `1,1` | `1,1` | `1,1,1,1` |
| `-3,-1` | `-2,0` | `-3,-2,-1,0` |

## Hints

1. `dummy := &ListNode{}` and `tail := dummy`.
2. Compare `a.Val <= b.Val` for stability.
3. After the loop, splice the non-empty remainder in one assignment.
4. Return `dummy.Next`, never `dummy`.

## Follow-ups

- Merge `k` sorted lists. (Heap of heads — module 11 — is O(N log k); repeated pairwise
  merging is O(N log k) too but with a different constant.)
- Merge sort a linked list in O(n log n) time, O(log n) space.
- Add two numbers stored as reversed digits (LeetCode 2).
- Make the merge stable and *verify* it: with equal values, nodes from `a` must come first.
- What changes if the result must not alias the inputs?
