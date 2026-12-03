# Validate User

**Module:** 07-errors · **Difficulty:** Easy · **Target:** 15 min

## Theory

Validation is the cleanest place to learn **custom error types**, because the caller
usually needs to know *which field* failed, not just that something failed. A struct error
carries that data:

```go
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("%s: %s", e.Field, e.Message)
}
```

Why a pointer receiver: the error is created once, returned as `error`, and the caller
extracts it with `errors.As(err, &ve)`. Pointer receivers are the convention for custom
error types and make the `As` target unambiguous.

Validating multiple fields: return the **first** failure in a documented order, or collect
all of them. Returning one is simpler and is what this exercise specifies; the follow-up
asks for the aggregate version.

Trimming: `strings.TrimSpace` before the empty check, so `"   "` is invalid. Say why —
users type spaces.

## Task

Implement the stubs in `validate-user.go`:

```go
type User struct {
    Name string
    Age  int
}

type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string
func ValidateUser(u User) error
```

Rules, checked **in this order**:

1. `strings.TrimSpace(u.Name)` is empty → `*ValidationError{Field: "name", ...}`.
2. `u.Age < 13` → `*ValidationError{Field: "age", ...}`.
3. `u.Age > 150` → `*ValidationError{Field: "age", ...}`.

Otherwise return `nil`.

`Error()` must be a human-readable sentence that includes the field name.

## Examples

```
ValidateUser({"Ada", 36})        -> nil
ValidateUser({"  Ada  ", 36})    -> nil
ValidateUser({"", 30})           -> *ValidationError{Field: "name"}
ValidateUser({"   ", 30})        -> *ValidationError{Field: "name"}
ValidateUser({"Ada", 12})        -> *ValidationError{Field: "age"}
ValidateUser({"Ada", 151})       -> *ValidationError{Field: "age"}
ValidateUser({"", 5})            -> name error (name checked first)
```

## Constraints

- `0 <= len(Name) <= 1000`, `-10^9 <= Age <= 10^9`
- Must return `nil` (not a typed-nil pointer) on success.

## Complexity target

- Time **O(len(name))**, space **O(1)**.

## Test cases (see `validate-user_test.go`)

| name | age | expected |
|------|-----|----------|
| `"Ada"` | 36 | nil |
| `" Ada "` | 36 | nil |
| `"Ada"` | 13 | nil |
| `"Ada"` | 150 | nil |
| `""` | 30 | field `name` |
| `"   "` | 30 | field `name` |
| `"Ada"` | 12 | field `age` |
| `"Ada"` | 151 | field `age` |
| `""` | 5 | field `name` (order) |
| `"Ada"` | -1 | field `age` |

## Hints

1. `if strings.TrimSpace(u.Name) == "" { return &ValidationError{...} }`.
2. `Field` must be exactly `"name"` or `"age"` — the tests compare it.
3. `Error()`: `fmt.Sprintf("%s: %s", e.Field, e.Message)` is enough.
4. Verify with `var ve *ValidationError; errors.As(err, &ve)` in your head before running.

## Follow-ups

- Collect **all** validation failures: `[]error` plus `errors.Join` (Go 1.20+), or a
  `ValidationErrors` type implementing `Unwrap() []error`.
- Add a `Code() string` method for API error codes.
- Validate an entire slice of users and report failures with their index.
- Why must the `errors.As` target be `**ValidationError` (pointer to pointer)?
