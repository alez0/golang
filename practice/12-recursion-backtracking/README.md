# 12 · Recursion & Backtracking

**Focus:** the choose → explore → unchoose template, result copying, pruning.
**Go APIs:** closures, `sort.Ints`, slices as the path buffer.
**Target time:** 20–30 min per problem.

| # | Problem | Difficulty | Target |
|---|---------|-----------|--------|
| 1 | [subsets](subsets.md) | Medium | 25 min |
| 2 | [permutations](permutations.md) | Medium | 25 min |

## Theory you must be able to recite

Every backtracking solution is the same skeleton:

```go
var dfs func(start int)
dfs = func(start int) {
    record(path)                 // or check a terminal condition
    for i := start; i < len(nums); i++ {
        path = append(path, nums[i])  // choose
        dfs(i + 1)                    // explore
        path = path[:len(path)-1]     // unchoose
    }
}
```

The three things that break this in Go:

1. **`path` aliasing.** `result = append(result, path)` stores a *slice header* that keeps
   pointing at the same backing array. Later appends mutate the recorded answers. You must
   copy: `append([]int(nil), path...)`.
2. **Closure self-reference.** Declare `var dfs func(...)` first, then assign; a single
   `dfs := func(...)` that calls itself does not compile.
3. **Index vs value semantics.** `start = i+1` gives combinations; `i` alone allows reuse
   (coin change); a `used []bool` gives permutations.

Complexities: subsets → 2ⁿ results, O(n·2ⁿ) output size; permutations → n! results,
O(n·n!) output. Anything that prints all of them is at least that expensive — say it before
the interviewer does.

## Pruning (the part that earns points)

- Sort the input, then `if nums[i] > remaining { break }` for "combination sum".
- Skip duplicates with `if i > start && nums[i] == nums[i-1] { continue }`.
- Stop early when the path length reaches `k`.

## Review checklist

- [ ] Can write `subsets` from memory, including the copy.
- [ ] Can explain why sorting makes duplicate-skipping work.
- [ ] Knows when to use `start` vs `used`.
- [ ] Re-solved one problem from a blank file.
