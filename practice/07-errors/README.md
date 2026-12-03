# 07 · Errors

**Focus:** sentinel errors, custom error types, wrapping, `errors.Is` / `errors.As`.
**Go APIs:** `errors.New`, `fmt.Errorf` with `%w`, `errors.Is`, `errors.As`, `errors.Join`.
**Target time:** 15–25 min per problem.

| # | Problem | Difficulty | Target |
|---|---------|-----------|--------|
| 1 | [validate-user](validate-user.md) | Easy | 15 min |
| 2 | [error-wrapping](error-wrapping.md) | Medium | 25 min |

## Theory you must be able to recite

- `error` is an interface with one method: `Error() string`. Any type with that method is
  an error. No inheritance, no checked exceptions.
- **Sentinel errors** (`var ErrNotFound = errors.New("not found")`) are for conditions the
  caller must branch on. Export them, prefix the name with `Err`.
- **Custom types** (`type ValidationError struct{ Field string }`) are for carrying data.
  Implement `Error()` on the **pointer** so `errors.As` can fill in the target.
- `%w` wraps: `fmt.Errorf("load config: %w", err)` keeps the chain for `errors.Is/As`.
  `%v` flattens it — the information becomes a string and nothing else.
- `errors.Is(err, target)` walks the chain comparing by identity (or `Is` method).
  `errors.As(err, &target)` walks the chain looking for a *type* match.
- Never compare `err == errSentinel` on wrapped errors — that is exactly what `Is` fixes.
- Returning a typed nil pointer as `error` yields a **non-nil** error. Return `nil`
  literally.
- `panic` is for programmer bugs, not expected failures. Recover only at goroutine or
  server boundaries.

## Common pitfalls

- `if err != nil { return err }` when you should add context (`fmt.Errorf("...: %w", err)`).
- Losing the chain with `%v`, then wondering why `errors.Is` fails.
- Defining `func (e *MyErr) Error()` and returning `MyErr{}` (value) — `errors.As` to
  `*MyErr` then fails because the chain holds a value, not a pointer.
- Logging an error **and** returning it → duplicate noise at every layer.

## Review checklist

- [ ] Can write a custom error type with `Unwrap` from memory.
- [ ] Can explain the difference between `Is` and `As` in one sentence each.
- [ ] Knows why `%w` matters.
- [ ] Re-solved one problem from a blank file.
