# 06 · Structs & Interfaces

**Focus:** methods, value vs pointer receivers, interface satisfaction, `sort.Interface`.
**Go APIs:** method sets, embedding, `any`, type assertion, `sort.Interface`, `fmt.Stringer`.
**Target time:** 15–25 min per problem.

| # | Problem | Difficulty | Target |
|---|---------|-----------|--------|
| 1 | [shape-area](shape-area.md) | Easy | 15 min |
| 2 | [sort-records](sort-records.md) | Medium | 25 min |

## Theory you must be able to recite

- **Method set rules.** A value `T` has the methods declared with a value receiver. A
  pointer `*T` has both value- and pointer-receiver methods. This is why `*T` satisfies
  more interfaces than `T`.
- Interfaces are satisfied **implicitly**. There is no `implements` keyword; you assert
  satisfaction at compile time with `var _ Shape = (*Rectangle)(nil)`.
- Storing a `nil` pointer in an interface makes the interface **non-nil**:
  `var r *Rectangle; var s Shape = r; s != nil` is `true`. This is the nil-interface trap.
- An empty struct `struct{}` has size 0 — useful for sets.
- Embedding promotes fields and methods: `type Manager struct { Employee }` gives
  `Manager` all of `Employee`'s methods, but the receiver is still the embedded value.
- `sort.Interface` is `Len`, `Less`, `Swap`. `Less` must be a strict weak ordering, and
  `sort.Sort` is **not stable**; `sort.Stable` is.
- Prefer `sort.Slice` for one-off sorts and a named `sort.Interface` type only when the
  ordering is part of the API (as in this module).

## Common pitfalls

- Mixing receiver kinds on the same type → confusing method sets. Be consistent.
- Mutating a value receiver: the change is lost. Need a pointer receiver.
- Comparing structs holding slices/maps: not comparable, compile error.
- Returning `*T(nil)` as `error` → non-nil error. (Module 07.)
- Copying a struct that contains a `sync.Mutex` — `go vet` flags it.

## Review checklist

- [ ] Can state the method-set rule without notes.
- [ ] Can explain the typed-nil-in-interface trap.
- [ ] Can implement `sort.Interface` from memory.
- [ ] Re-solved one problem from a blank file.
