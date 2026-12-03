# Error Wrapping

**Module:** 07-errors · **Difficulty:** Medium · **Target:** 25 min

## Theory

Layered code must add context **without destroying** the original error. That is what
`fmt.Errorf` with `%w` does:

```go
return fmt.Errorf("find user %d: %w", id, ErrTimeout)
```

The resulting error's message is the concatenation, but it also has an `Unwrap() error`
method returning `ErrTimeout`. `errors.Is` and `errors.As` walk that chain.

| Call | Question it answers |
|------|---------------------|
| `errors.Is(err, ErrTimeout)` | is `ErrTimeout` anywhere in the chain? |
| `errors.As(err, &qe)` | is there a `*QueryError` anywhere in the chain? |
| `errors.Unwrap(err)` | one step down (rarely used directly) |

A custom wrapper type gives you both a stable type and a cause:

```go
type QueryError struct {
    ID  int
    Err error
}

func (e *QueryError) Error() string { return fmt.Sprintf("query user %d: %v", e.ID, e.Err) }
func (e *QueryError) Unwrap() error { return e.Err }
```

With `Unwrap` defined, `errors.Is(err, ErrNotFound)` works through your custom type.

`IsRetryable` shows the practical payoff: retry policy should not type-switch on concrete
errors at every call site — it asks the chain a question.

## Task

Implement the stubs in `error-wrapping.go`:

```go
var (
    ErrNotFound = errors.New("not found")
    ErrTimeout  = errors.New("timeout")
)

type QueryError struct {
    ID  int
    Err error
}

func (e *QueryError) Error() string
func (e *QueryError) Unwrap() error
func FindUser(id int) (User, error)
func IsRetryable(err error) bool
```

`FindUser` behaviour:

| id | result |
|----|--------|
| `id <= 0` | `&QueryError{ID: id, Err: ErrNotFound}` |
| `id == 999` | an error wrapping `ErrTimeout` (a `fmt.Errorf` is fine) |
| otherwise | `User{Name: "user-<id>", Age: 30}`, `nil` error |

`IsRetryable(err)` returns `true` iff `ErrTimeout` is in the chain; `nil` is not retryable.

## Examples

```
FindUser(42)  -> User{Name:"user-42", Age:30}, nil
FindUser(0)   -> QueryError{ID:0, Err:ErrNotFound}
FindUser(999) -> wrapped ErrTimeout

errors.Is(FindUser(0).err, ErrNotFound)   -> true
errors.As(FindUser(0).err, &qe)           -> true, qe.ID == 0
IsRetryable(FindUser(999))                -> true
IsRetryable(FindUser(0))                  -> false
IsRetryable(nil)                          -> false
```

## Constraints

- `-10^6 <= id <= 10^6`
- `Error()` must never panic, even for a zero-value `QueryError`.
- Do not compare errors with `==` outside `errors.Is`.

## Complexity target

- Time **O(1)**, space **O(1)**.

## Test cases (see `error-wrapping_test.go`)

| case | assertion |
|------|-----------|
| `FindUser(42)` | no error, name `user-42` |
| `FindUser(1)` | no error, name `user-1` |
| `FindUser(0)` | `Is(err, ErrNotFound)`, `As` gives `ID == 0` |
| `FindUser(-5)` | `Is(err, ErrNotFound)`, `As` gives `ID == -5` |
| `FindUser(999)` | `Is(err, ErrTimeout)` |
| `FindUser(999)` | `IsRetryable == true` |
| `FindUser(0)` | `IsRetryable == false` |
| `IsRetryable(nil)` | false |
| `IsRetryable(ErrNotFound)` | false |
| `IsRetryable(fmt.Errorf("x: %w", ErrTimeout))` | true |

## Hints

1. `func (e *QueryError) Unwrap() error { return e.Err }` — one line, enables `Is`.
2. In `FindUser`, `if id <= 0 { return User{}, &QueryError{ID: id, Err: ErrNotFound} }`.
3. For 999: `return User{}, fmt.Errorf("find user %d: %w", id, ErrTimeout)`.
4. `IsRetryable`: `return err != nil && errors.Is(err, ErrTimeout)`.

## Follow-ups

- Add a `StatusCode()` method to `QueryError` and a `HTTPStatus(err) int` helper that walks
  the chain with `errors.As`.
- Implement `Is(target error) bool` on `QueryError` to make it match a category error.
- Use `errors.Join` to return two failures at once and show how `Is` behaves on it.
- Why does `fmt.Errorf("...: %v", err)` break `errors.Is`, and when is that acceptable?
