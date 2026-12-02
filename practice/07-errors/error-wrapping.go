package errs

import "errors"

// Sentinel errors used by FindUser and IsRetryable.
var (
	ErrNotFound = errors.New("not found")
	ErrTimeout  = errors.New("timeout")
)

// QueryError wraps a lookup failure with the id that caused it.
type QueryError struct {
	ID  int
	Err error
}

// Error implements the error interface.
//
// TODO: implement: mention the id and the underlying cause.
func (e *QueryError) Error() string {
	return ""
}

// Unwrap exposes the underlying cause to errors.Is and errors.As.
//
// TODO: implement.
func (e *QueryError) Unwrap() error {
	return nil
}

// FindUser returns the user with the given id.
//
// TODO: implement per the table in error-wrapping.md.
func FindUser(id int) (User, error) {
	return User{}, nil
}

// IsRetryable reports whether err is or wraps ErrTimeout.
//
// TODO: implement.
func IsRetryable(err error) bool {
	return false
}
