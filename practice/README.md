# Go Interview Practice — Master Plan

A self-contained training repo for HackerRank-style coding tests and Go interviews.
Every topic is a directory. Every problem is three files with the same base name:

| File | Who writes it | Purpose |
|------|---------------|---------|
| `<problem>.md` | already written | theory, spec, examples, constraints, test cases |
| `<problem>.go` | **you** (stub provided) | your solution — replace the `panic`/zero-value body |
| `<problem>_test.go` | already written | the contract. Do not edit it to make tests pass |

Start here: [`PROGRESS.md`](PROGRESS.md) tracks what you have done.

---

## 1. Goal & success criteria

Target: pass a 90-minute HackerRank-style screen and a live Go interview.

You are ready when you can, without notes:

- Solve an **easy** problem in ≤ 15 min and a **medium** in ≤ 35 min, tests green on the first or second run.
- State time/space complexity of your own solution immediately after writing it.
- Explain Go-specific traps: slice aliasing, map ordering, `rune` vs `byte`, nil interface, `%w` wrapping, `sync.Mutex` vs channels.
- Read input from `os.Stdin` with `bufio` and print exact output under a time limit.

---

## 2. Directory map

```
practice/
├── README.md                 ← you are here (master plan)
├── PROGRESS.md               ← checklist, update after every problem
├── go.mod                    ← module "practice"
├── Makefile                  ← test helpers
├── 01-fundamentals/          numbers, loops, edge cases
├── 02-strings/               runes, builders, anagrams
├── 03-arrays-slices/         two pointers, prefix sums, Kadane
├── 04-maps-sets/             frequency maps, seen sets
├── 05-sorting-searching/     binary search, sort.Slice, intervals
├── 06-structs-interfaces/    methods, embedding, interfaces
├── 07-errors/                sentinel errors, wrapping, errors.Is/As
├── 08-stacks-queues/         LIFO/FIFO, monotonic stack
├── 09-linked-lists/          pointer surgery
├── 10-trees/                 BST invariants, traversal
├── 11-heaps-priority/        container/heap, top-K
├── 12-recursion-backtracking/ subsets, permutations
├── 13-graphs/                grids, adjacency lists, topological sort
├── 14-dynamic-programming/   bottom-up DP, LIS
├── 15-bit-math/              XOR tricks, masking
├── 16-concurrency/           goroutines, mutex, worker pools
├── 17-io-json-cli/           io.Reader, encoding/json, validation
└── 18-interview-mock/        timed mock sets, no new code
```

Each topic directory has its own `README.md` with the API cheat sheet, the problem
order, and a review checklist.

---

## 3. The daily loop (60–90 min)

1. **Warm-up (10 min).** Re-solve from scratch a problem you finished 2+ days ago.
   Delete the body, keep the tests. Speed comes from repetition, not novelty.
2. **Read the spec (5 min).** Read only `<problem>.md`. Write the signature, the
   invariant, and the target complexity *before* typing code.
3. **Implement (25–35 min, timer on).** No autocomplete, no AI, no peeking at tests.
   If you are stuck for 10 min, write the brute force first, then improve.
4. **Run the tests.** `make test MODULE=02-strings`. Read the *first* failure, not all of them.
5. **Finish (10 min).** Say the complexity out loud, list the edge cases you handled,
   tick off `PROGRESS.md`, and add one line to the module's notes about what bit you.

### Rules that make the plan work

- Tests are the contract. Never loosen a test.
- If a test looks wrong, record it in `PROGRESS.md` instead of editing it.
- After passing, **delete your solution and re-solve it once from a blank file**.
  Nothing exposes a fake understanding faster.
- Keep a "gotchas" note per module; the night before the interview you read only those.

### Spaced repetition

| When | What |
|------|------|
| Same day | first solve |
| +2 days | blank-file re-solve |
| +7 days | explain the approach out loud, then re-solve if slow |
| +21 days | one-liner recall of the invariant and complexity |

---

## 4. Six-week schedule

| Week | Dates | Modules | Focus |
|------|-------|---------|-------|
| 1 | Dec 2 – 8 | 01, 02, 03 | loops, runes, slices, two pointers |
| 2 | Dec 9 – 15 | 04, 05, 06, 07 | maps, binary search, interfaces, errors |
| 3 | Dec 16 – 22 | 08, 09, 10 | stacks, pointers, trees |
| 4 | Dec 23 – 29 | 11, 12, 13 | heaps, backtracking, graphs |
| 5 | Dec 30 – Jan 5 | 14, 15, 16, 17 | DP, bits, concurrency, I/O |
| 6 | Jan 6 – 12 | 18 | three timed mock sets + re-solve every failure |

If you fall behind, drop new problems before dropping re-solves. A solved-then-forgotten
problem is worth less than a re-solved one.

---

## 5. Commands

```bash
cd practice

make list                       # every problem in the repo
make test MODULE=03-arrays-slices
make test-one MODULE=03-arrays-slices TEST=TestTwoSum
make test-all                   # everything (some will fail until you solve them)
make race                       # concurrency module with -race
make fmt vet                    # formatting and static checks
```

Plain Go equivalents:

```bash
go test ./03-arrays-slices/ -run TestTwoSum -v
go test ./... 2>&1 | grep -v '^ok'
```

---

## 6. HackerRank / take-home mechanics in Go

Most failures in online tests are I/O failures, not algorithm failures.

```go
// Fast input: bufio.Scanner is enough for ~1e6 tokens.
sc := bufio.NewScanner(os.Stdin)
sc.Buffer(make([]byte, 1<<20), 1<<20) // raise the 64 KiB line limit
sc.Scan()
n, _ := strconv.Atoi(sc.Text())

// Iterate tokens regardless of line breaks.
sc.Split(bufio.ScanWords)
for sc.Scan() { /* ... */ }

// Fast output: one builder, one write.
var out strings.Builder
fmt.Fprintf(&out, "%d\n", answer)
fmt.Print(out.String())
```

Checklist before submitting:

- [ ] Does the answer need a trailing newline? (usually yes)
- [ ] Are you reading `T` test cases or a single case?
- [ ] `int` is 64-bit on the judge — but `int` vs `int64` conversions can overflow.
      Use `int64` for sums/products when constraints say `1e9`.
- [ ] Empty input must not panic.
- [ ] Do not print debug output.

---

## 7. Go gotchas that interviewers probe

| Trap | What to say / do |
|------|------------------|
| Slice aliasing | `b := a[:2]` shares backing array; `append` may mutate `a`. Use `slices.Clone` or `make`+`copy`. |
| `append` reallocation | never rely on capacity; always reassign `s = append(s, x)`. |
| Map iteration order | random by design. Sort keys when output must be stable. |
| `for _, v := range` capture | fixed in Go 1.22; in older code, copy the variable. |
| `string` indexing | yields `byte`. Use `for i, r := range s` or `[]rune` for Unicode. |
| `len(s)` | bytes, not characters. `utf8.RuneCountInString` for runes. |
| Integer division | `-7/2 == -3` (truncates toward zero); `%` keeps the sign of the dividend. |
| Nil interface | an interface holding a typed nil pointer is **not** `== nil`. |
| `defer` | LIFO, arguments evaluated at defer time. `defer f.Close()` inside a loop leaks. |
| Strings | immutable. Concatenate in a loop → O(n²). Use `strings.Builder`. |
| `sort.Slice` | not stable; use `sort.SliceStable` for tie-breaking by original order. |
| `container/heap` | needs `Len/Less/Swap/Push/Pop` on a named slice type; `Pop` returns `any`. |
| `sync.WaitGroup` | `Add` before `go`, `Done` in the goroutine, `Wait` in the parent. |
| Locking | never hold a mutex across a channel send or a blocking call. |
| `time.After` in loops | allocates per iteration; prefer `time.NewTimer` + `Reset`. |
| `errors.Is/As` | compare wrapped errors with `Is`, extract types with `As`; build with `%w`. |
| Float equality | compare with epsilon: `math.Abs(got-want) < 1e-9`. |

---

## 8. Complexity targets by pattern

| Pattern | Typical cost | Signal in the statement |
|---------|--------------|-------------------------|
| Hash map / set | O(n) time, O(n) space | "count", "duplicate", "seen" |
| Two pointers | O(n) | sorted array, palindrome, pair sum |
| Binary search | O(log n) | sorted, "minimum capacity", monotonic predicate |
| Sliding window | O(n) | "longest/shortest subarray with …" |
| Sort + scan | O(n log n) | intervals, "kth", grouping |
| Monotonic stack | O(n) | next greater element, histogram |
| Heap of size k | O(n log k) | "top k", "kth largest" in a stream |
| DFS/BFS | O(V+E) | grid, graph, islands, shortest unweighted path |
| Backtracking | O(2ⁿ) / O(n!) | "all combinations/permutations" |
| 1-D DP | O(n) / O(n·W) | "minimum coins", "ways to reach" |
| Bits | O(32·n) | XOR, parity, subsets as masks |

---

## 9. After you finish a module

1. All tests in that directory green (`go test ./<module>/`).
2. `PROGRESS.md` updated.
3. You can explain each problem's invariant in two sentences.
4. One blank-file re-solve done for the hardest problem of the module.
5. Move on — do not polish.

When all 17 code modules are green, run [`18-interview-mock`](18-interview-mock/README.md).
