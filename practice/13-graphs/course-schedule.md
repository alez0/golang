# Course Schedule (Cycle Detection)

**Module:** 13-graphs · **Difficulty:** Medium · **Target:** 35 min

## Theory

Prerequisites form a directed graph: an edge `prereq -> course` (you must finish `prereq`
before `course`). All courses can be finished iff the graph has **no directed cycle**.

Two standard solutions:

**A. Kahn's algorithm (BFS on in-degree).**

```
inDegree[v] = number of incoming edges
queue = all v with inDegree[v] == 0
processed = 0
while queue:
    u = dequeue; processed++
    for v in adj[u]: if --inDegree[v] == 0 { enqueue v }
return processed == numCourses
```

If a cycle exists, the cycle's nodes never reach in-degree 0, so `processed < numCourses`.
This is iterative, has no recursion-depth risk, and also gives you a topological order for
free — mention that.

**B. DFS with three colours.**

- white (0): unvisited
- grey (1): on the current recursion stack
- black (2): fully processed

Reaching a grey node means a back edge → cycle. O(V+E) but O(V) recursion depth.

Edge direction is the usual tripping point: `prereqs[i] = [a, b]` means *take b before a*,
so the edge is `b -> a`. If you reverse it you still detect cycles correctly here, but you
would produce a wrong topological order in the follow-up. Say the convention out loud.

Self-loop `[0,0]` and duplicate edges are both cycles/no-ops respectively; both are covered
by the tests.

## Task

Implement:

```go
func CanFinish(numCourses int, prereqs [][2]int) bool
```

- Courses are numbered `0..numCourses-1`.
- `prereqs[i] = {course, prerequisite}`: you must take `prerequisite` first.
- Return `true` iff all courses can be completed (graph is a DAG).
- `numCourses == 0` returns `true`.

## Examples

```
CanFinish(2, [[1,0]])                          -> true
CanFinish(2, [[1,0],[0,1]])                    -> false
CanFinish(4, [[1,0],[2,0],[3,1],[3,2]])        -> true
CanFinish(1, [])                               -> true
CanFinish(3, [[0,1],[1,2],[2,0]])              -> false
CanFinish(3, [[1,0],[2,1]])                    -> true
CanFinish(2, [[0,0]])                          -> false   // self-loop
CanFinish(0, [])                               -> true
```

## Constraints

- `0 <= numCourses <= 2000`
- `0 <= len(prereqs) <= 5000`
- `0 <= course, prerequisite < numCourses` (except the `numCourses == 0` case).

## Complexity target

- Time **O(V+E)**, space **O(V+E)**.

## Test cases (see `course-schedule_test.go`)

| numCourses | prereqs | expected |
|-----------|---------|----------|
| 2 | `[[1,0]]` | true |
| 2 | `[[1,0],[0,1]]` | false |
| 4 | `[[1,0],[2,0],[3,1],[3,2]]` | true |
| 1 | `[]` | true |
| 0 | `[]` | true |
| 3 | `[[0,1],[1,2],[2,0]]` | false |
| 3 | `[[1,0],[2,1]]` | true |
| 2 | `[[0,0]]` | false |
| 5 | diamond with duplicate edge | true |

## Hints

1. Build `adj := make([][]int, numCourses)` and `in := make([]int, numCourses)`.
2. For each `{course, prereq}`: `adj[prereq] = append(adj[prereq], course); in[course]++`.
3. Seed the queue with every index whose in-degree is 0.
4. Dequeue with `q = q[1:]`; count processed nodes; compare at the end.

## Follow-ups

- Return one valid course order (`[]int`), or an empty slice if impossible.
- Return **all** valid orders (backtracking) — what is the worst-case output size?
- Minimum semesters with unlimited parallelism — that is the **longest** path in the DAG
  (level-by-level Kahn).
- Course schedule with prerequisites as pairs but 1-indexed input.
- DFS colour version: write it and compare readability with Kahn.
