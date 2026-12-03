# 18 · Mock Interviews

No new material. Three timed sets that reuse problems you have already solved. The point is
**recall under time pressure**, not novelty.

## Protocol

1. Pick a set. Set a timer for the stated budget.
2. Create a fresh directory outside the repo (or `git stash` your work) so you cannot peek
   at your old solution.
3. Write the solution **and** the table-driven test yourself, from a blank file. The tests
   in the modules are the reference; reproduce their spirit, not their exact code.
4. When the timer rings, stop typing.
5. Grade yourself with the rubric below and log it in `PROGRESS.md`.
6. Only then diff against your earlier solution and the module tests.

**Rules**

- No AI, no autocomplete, no stack overflow. Official Go docs (`pkg.go.dev`) are allowed for
  the first mock only.
- Talk out loud if you can record yourself; interviews are graded on narration as much as
  correctness.
- If you fail a problem, that is data. Log the failure mode: misread spec, wrong pattern,
  bug in edge case, panic, ran out of time.

## Scoring rubric (per problem)

| Score | Meaning |
|-------|---------|
| 3 | Correct, tests pass first try, complexity stated, edge cases handled |
| 2 | Correct after debugging, complexity stated |
| 1 | Wrong or incomplete, but the approach was right |
| 0 | Wrong approach or no solution |

**Pass bar:** 7/9 for mock 1, 7/9 for mock 2, 6/9 for mock 3 (the I/O problem is heavier).

## Debrief questions (5 min, after every mock)

1. Which problem took the longest, and was the time spent thinking or debugging?
2. Did you state the complexity before writing code, or after?
3. Which edge case did you forget? (empty input, single element, duplicates, overflow,
   negative numbers, nil)
4. Did you reach for the right pattern immediately? If not, what signal did you miss in the
   statement?
5. What one thing will you drill before the next mock?

## Sets

| Set | Budget | Problems | Focus |
|-----|--------|----------|-------|
| [mock-01](mock-01.md) | 60 min | binary-search, valid-parentheses, reverse-words | warm-up, no notes |
| [mock-02](mock-02.md) | 90 min | max-subarray, daily-temperatures, course-schedule | algorithms |
| [mock-03](mock-03.md) | 90 min | coin-change, top-k-frequent, json-inventory | DP + heap + I/O |

## After all three

- Every score-1-or-below problem goes back into the rotation with a 3-day re-solve.
- Read your own notes column in `PROGRESS.md`. The same mistake twice is the thing to fix.
- Do one final pass: re-solve the two problems you liked least. Liking is not a criterion.
