# Sort Records

**Module:** 06-structs-interfaces · **Difficulty:** Medium · **Target:** 25 min

## Theory

Two ways to sort in Go, and interviews want both:

1. **`sort.Slice`** — a closure comparator. Short, no new type, fine for one-off sorts.
2. **`sort.Interface`** — a named type with `Len`, `Less`, `Swap`. Worth it when the
   ordering is part of an API or you need `sort.Sort`/`sort.Stable`/`sort.IsSorted`.

```go
type ByScore []Record

func (b ByScore) Len() int      { return len(b) }
func (b ByScore) Less(i, j int) bool {
    if b[i].Score != b[j].Score {
        return b[i].Score > b[j].Score // descending score
    }
    return b[i].Name < b[j].Name       // ascending name
}
func (b ByScore) Swap(i, j int) { b[i], b[j] = b[j], b[i] }
```

Rules that matter:

- `Less` is a **strict** ordering: never `<=`. Equal elements must return `false` both ways.
- Multi-key ordering is one comparator with tie-breakers — do **not** run two sorts unless
  the second is stable (`sort.SliceStable`).
- `sort.Sort` mutates the slice it is given. If the API must not mutate the caller's data,
  copy first: `out := append([]Record(nil), recs...)`.

## Task

Implement both forms in `sort-records.go`:

```go
type Record struct {
    Name  string
    Score int
}

func SortRecords(recs []Record) []Record     // returns a NEW sorted slice
type ByScore []Record                       // implements sort.Interface
```

Ordering for both: **Score descending**, ties broken by **Name ascending**.

- `SortRecords` must not modify `recs`.
- `SortRecords(nil)` and `SortRecords([])` return a slice of length 0.
- `ByName`/`ByScore` must work with standard `sort.Sort(ByScore(recs))`.

## Examples

```
in : Alice 90, Bob 85, Cara 90, Dan 70, Eve 85
out: Alice 90, Cara 90, Bob 85, Eve 85, Dan 70
```

## Constraints

- `0 <= len(recs) <= 10^5`
- Names are unique and non-empty ASCII.
- `-10^6 <= Score <= 10^6`

## Complexity target

- Time **O(n log n)**, space **O(n)** for the copy in `SortRecords` (O(1) extra for `sort.Sort`).

## Test cases (see `sort-records_test.go`)

| case | expected order |
|------|----------------|
| mixed scores | Alice 90, Cara 90, Bob 85, Eve 85, Dan 70 |
| all equal scores | alphabetical |
| single record | unchanged |
| empty | length 0 |
| negative scores | descending numerically |
| caller's slice | unchanged after `SortRecords` |
| `sort.Sort(ByScore(...))` | same order as `SortRecords` |

## Hints

1. Write `Less` with the tie-break **inside** one function.
2. In `SortRecords`, copy with `out := make([]Record, len(recs)); copy(out, recs)` then
   `sort.Sort(ByScore(out))` — reusing the interface keeps one source of truth.
3. `sort.IsSorted` is a free self-check.

## Follow-ups

- Add a `ByAge` ordering and a function that sorts by an arbitrary list of keys.
- Why is `sort.Sort` not stable, and when does that matter here?
- Convert `ByScore` to `slices.SortFunc` (Go 1.21+). What does the comparator return now
  (`int`, not `bool`), and why is that easier to get right?
- Make `Record` implement `fmt.Stringer` and print the whole slice with one `%v`.
