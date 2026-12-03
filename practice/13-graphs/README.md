# 13 · Graphs

**Focus:** adjacency lists, grid traversal, cycle detection, topological order.
**Go APIs:** `map[int][]int`, `[][]int` grids, slices as queues, `container/list`.
**Target time:** 25–35 min per problem.

| # | Problem | Difficulty | Target |
|---|---------|-----------|--------|
| 1 | [number-of-islands](number-of-islands.md) | Medium | 25 min |
| 2 | [course-schedule](course-schedule.md) | Medium | 35 min |

## Theory you must be able to recite

- **Representations.** Adjacency list `map[int][]int` (or `[][]int` when nodes are
  `0..n-1`) is O(V+E) space and the default. A matrix is O(V²) and only worth it for dense
  graphs or O(1) edge queries.
- **BFS** gives shortest paths in *unweighted* graphs; **DFS** is for reachability, cycles,
  and topological order. Both need a `visited` set, or a colour array (`white/grey/black`)
  when you must detect cycles.
- **Grids are implicit graphs.** Four neighbours: `(r±1,c)`, `(r,c±1)`. Bounds-check before
  accessing. A visited set is required, otherwise the traversal loops forever.
- **Topological sort** exists iff the graph is a DAG. Kahn's algorithm: repeatedly take a
  node with in-degree 0; if you process fewer than V nodes, there is a cycle. DFS alternative:
  a "back edge" (visiting a grey node) means a cycle.
- **Weighted** shortest path needs Dijkstra with a min-heap (module 11) — BFS is wrong once
  edges have different weights.
- Union-Find answers connectivity questions; worth mentioning even if not implemented.

## Complexity cheat sheet

| Problem | Time | Space |
|---------|------|-------|
| Grid DFS/BFS | O(V+E) ≈ O(rows·cols) | O(rows·cols) |
| Adjacency list BFS/DFS | O(V+E) | O(V) |
| Kahn's topological sort | O(V+E) | O(V) |
| Dijkstra (binary heap) | O((V+E) log V) | O(V) |

## Review checklist

- [ ] Can write a 4-direction grid flood fill from memory.
- [ ] Can explain why BFS finds shortest unweighted paths and Dijkstra is needed otherwise.
- [ ] Can detect a cycle with both Kahn and DFS colouring.
- [ ] Re-solved one problem from a blank file.
