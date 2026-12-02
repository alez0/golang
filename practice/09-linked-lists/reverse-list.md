# Reverse Linked List

**Module:** 09-linked-lists · **Difficulty:** Easy · **Target:** 15 min

## Theory

Reversal is a three-pointer dance. At the start of each iteration:

- `prev` is the already-reversed prefix,
- `cur` is the node being moved,
- `next` is the untouched remainder.

The order of the four statements is the entire exercise:

```go
for cur != nil {
    next = cur.Next // 1. save the rest BEFORE overwriting
    cur.Next = prev // 2. reverse this node's pointer
    prev = cur      // 3. prev advances to this node
    cur = next      // 4. move on
}
return prev
```

Get step 1 wrong and the list is truncated to one node — the most common interview bug.
Get the return value wrong (`cur` instead of `prev`) and you return `nil`.

Iterative is O(n) time, O(1) space. Recursive is O(n)/O(n) and a reasonable answer if the
interviewer asks for it, but it will blow the stack for very long lists.

## Task

Implement:

```go
func ReverseList(head *ListNode) *ListNode
```

- Return the new head of the reversed list.
- `nil` input returns `nil`; a single node returns itself.
- Do not allocate new nodes; rewire in place.

## Examples

```
ReverseList(1 -> 2 -> 3) -> 3 -> 2 -> 1
ReverseList(nil)         -> nil
ReverseList(1)           -> 1
ReverseList(1 -> 2)      -> 2 -> 1
```

## Constraints

- `0 <= list length <= 5000`
- `-5000 <= Val <= 5000`

## Complexity target

- Time **O(n)**, space **O(1)**.

## Test cases (see `reverse-list_test.go`)

| input | expected |
|-------|----------|
| `1,2,3` | `3,2,1` |
| `1` | `1` |
| `nil` | `nil` |
| `1,2` | `2,1` |
| `1..5` | `5..1` |
| `7,7,7` | `7,7,7` |
| `-1,0,1` | `1,0,-1` |

## Hints

1. `var prev *ListNode`; `cur := head`.
2. Assign `next := cur.Next` first. The compiler will not warn you about the wrong order.
3. Return `prev` — after the loop `cur` is `nil` and `prev` is the old tail.
4. Write it on paper before typing; the statement order is the answer.

## Follow-ups

- Reverse only positions `m..n` (LeetCode 92).
- Reverse in groups of `k`; what do you do with a leftover partial group?
- Detect a cycle (Floyd's slow/fast) and find the cycle start.
- Palindrome check in O(1) space (find middle, reverse half, compare, restore).
- Does your solution still work if the list has 10⁷ nodes and the goroutine stack is small?
