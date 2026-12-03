package errs

import (
	"errors"
	"fmt"
	"testing"
)

func TestFindUserSuccess(t *testing.T) {
	tests := []struct {
		id       int
		wantName string
	}{
		{420, "user-420"},
		{1, "user-1"},
		{123456, "user-123456"},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.id), func(t *testing.T) {
			u, err := FindUser(tt.id)
			if err != nil {
				t.Fatalf("FindUser(%d) returned error: %v", tt.id, err)
			}
			if u.Name != tt.wantName {
				t.Errorf("Name = %q, want %q", u.Name, tt.wantName)
			}
			if u.Age != 30 {
				t.Errorf("Age = %d, want 30", u.Age)
			}
		})
	}
}

func TestFindUserNotFound(t *testing.T) {
	for _, id := range []int{0, -5, -1000000} {
		t.Run(fmt.Sprint(id), func(t *testing.T) {
			_, err := FindUser(id)
			if err == nil {
				t.Fatalf("FindUser(%d) = nil error, want not found", id)
			}
			if !errors.Is(err, ErrNotFound) {
				t.Errorf("errors.Is(err, ErrNotFound) = false for %v", err)
			}

			var qe *QueryError
			if !errors.As(err, &qe) {
				t.Fatalf("error is %T, want *QueryError", err)
			}
			if qe.ID != id {
				t.Errorf("QueryError.ID = %d, want %d", qe.ID, id)
			}
			if qe.Err == nil || !errors.Is(qe.Err, ErrNotFound) {
				t.Errorf("QueryError.Err = %v, want it to wrap ErrNotFound", qe.Err)
			}
			if err.Error() == "" {
				t.Error("Error() returned an empty string")
			}
		})
	}
}

func TestFindUserTimeout(t *testing.T) {
	_, err := FindUser(999)
	if err == nil {
		t.Fatal("FindUser(999) = nil error, want timeout")
	}
	if !errors.Is(err, ErrTimeout) {
		t.Errorf("errors.Is(err, ErrTimeout) = false for %v", err)
	}
	if !IsRetryable(err) {
		t.Errorf("IsRetryable(%v) = false, want true", err)
	}
}

func TestIsRetryable(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"not found", ErrNotFound, false},
		{"timeout", ErrTimeout, true},
		{"wrapped timeout", fmt.Errorf("db: %w", ErrTimeout), true},
		{"double wrapped timeout", fmt.Errorf("service: %w", fmt.Errorf("db: %w", ErrTimeout)), true},
		{"flattened timeout", fmt.Errorf("db: %v", ErrTimeout), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsRetryable(tt.err); got != tt.want {
				t.Errorf("IsRetryable(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}
