# Mock Set 01 — Warm-up

**Budget:** 60 minutes · **Pass bar:** 7/9 · **Allowed:** Go docs, no notes, no AI.

This set is deliberately easy. The grade is about **speed and narration**, not cleverness.

## Problem 1 — Binary search (10 min)

Implement `BinarySearch(nums []int, target int) int` on a sorted ascending slice. Return any
index of `target`, or `-1`.

Requirements:

- O(log n); write down the invariant before typing.
- Handle the empty slice and a two-element slice correctly.
- State what happens for duplicate values.

Reference: [`../05-sorting-searching/binary-search.md`](../05-sorting-searching/binary-search.md)

## Problem 2 — Valid parentheses (10 min)

Implement `ValidParentheses(s string) bool` for `()[]{}` only.

Requirements:

- O(n) time, O(n) space.
- Explain why the final stack-empty check is required.
- Handle `""`, `"("`, `")("`, `"([)]"`.

Reference: [`../08-stacks-queues/valid-parentheses.md`](../08-stacks-queues/valid-parentheses.md)

## Problem 3 — Reverse words (25 min)

Implement `ReverseWords(s string) string`: reverse word order, collapse whitespace runs,
trim the ends.

Requirements:

- O(n) time.
- Handle multiple spaces, tabs, newlines, empty input.
- Explain why `strings.Split(s, " ")` is the wrong tool.

Reference: [`../02-strings/reverse-words.md`](../02-strings/reverse-words.md)

## Problem 4 — stdin/stdout twist (10 min)

Write a `main.go` in a scratch directory that reads one line from stdin and prints
`ReverseWords` of it, followed by a newline. Run it with `go run main.go`.

Requirements:

- Use `bufio.Scanner`, not `fmt.Scanln`.
- Handle empty input without panicking.
- No debug output.

## Self-check before the timer ends

- [ ] Every function has a doc comment stating its contract.
- [ ] You said the complexity of each solution out loud.
- [ ] No test was loosened to pass.
- [ ] You wrote at least one test per problem yourself.

## Debrief

Record in `PROGRESS.md`:

| Problem | Score | Minutes | Failure mode |
|---------|-------|---------|--------------|
| binary-search | | | |
| valid-parentheses | | | |
| reverse-words | | | |
| stdin twist | | | |
