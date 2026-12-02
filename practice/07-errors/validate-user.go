package errs

import "fmt"

// User is the record validated by ValidateUser.
type User struct {
	Name string
	Age  int
}

// ValidationError describes a single failed field validation.
type ValidationError struct {
	Field   string
	Message string
}

// Error implements the error interface.
func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// ValidateUser checks the user's name and age, returning a
// *ValidationError for the first violation, or nil.
//
// TODO: implement name (trimmed, non-empty) then age (13..150).
// The tests in validate-user_test.go are the contract.
func ValidateUser(u User) error {
	return nil
}
