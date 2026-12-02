# Mock Set 02 — Algorithms

**Budget:** 90 minutes · **Pass bar:** 7/9 · **Allowed:** Go docs only.

Two array/stack problems and one graph problem. This is the shape of most 90-minute screens.

## Problem 1 — Maximum subarray (25 min)

Implement `MaxSubarray(nums []int) int` returning the largest sum of a non-empty contiguous
subarray.

Requirements:

- O(n) time, O(1) space (Kadane).
- All-negative input must return the largest element.
- Also return the start/end indices of the winning subarray — extend the signature to
  `MaxSubarrayRange(nums []int) (sum, start, end int)`.
- State the overflow risk with large values.

Reference: [`../03-arrays-slices/max-subarray.md`](../03-arrays-slices/max-subarray.md)

## Problem 2 — Daily temperatures (25 min)

Implement `DailyTemperatures(t []int) []int` for the next strictly warmer day.

Requirements:

- O(n) amortised with a monotonic stack.
- Explain the amortised argument out loud: each index is pushed once, popped once.
- Handle equal temperatures and a strictly decreasing input.

Reference: [`../08-stacks-queues/daily-temperatures.md`](../08-stacks-queues/daily-temperatures.md)

## Problem 3 — Course schedule (30 min)

Implement `CanFinish(numCourses int, prereqs [][2]int) bool`.

Requirements:

- O(V+E).
- Implement **Kahn's algorithm**; then, if time remains, describe the DFS colouring
  alternative.
- Handle a self-loop, a two-cycle, duplicate edges, and `numCourses == 0`.
- State the edge direction convention explicitly.

Reference: [`../13-graphs/course-schedule.md`](../13-graphs/course-schedule.md)

## Problem 4 — Follow-up questions (10 min, spoken)

Answer without code:

1. What would make BFS find shortest paths here but not in a weighted graph?
2. How would you return one valid course order instead of a boolean?
3. What is the output size of "all valid course orders", and why?

## Self-check before the timer ends

- [ ] Inputs are not mutated (or you documented that they are).
- [ ] Empty and single-element inputs are handled.
- [ ] Every loop has a termination argument.
- [ ] Complexity is written in the doc comment.

## Debrief

| Problem | Score | Minutes | Failure mode |
|---------|-------|---------|--------------|
| max-subarray | | | |
| daily-temperatures | | | |
| course-schedule | | | |
| follow-ups | | | |
