package errs

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateUser(t *testing.T) {
	tests := []struct {
		name      string
		user      User
		wantField string // "" means valid
	}{
		{"valid", User{Name: "Ada", Age: 36}, ""},
		{"valid with spaces", User{Name: "  Ada  ", Age: 36}, ""},
		{"lower boundary", User{Name: "Ada", Age: 13}, ""},
		{"upper boundary", User{Name: "Ada", Age: 150}, ""},
		{"empty name", User{Name: "", Age: 30}, "name"},
		{"whitespace name", User{Name: "   ", Age: 30}, "name"},
		{"too young", User{Name: "Ada", Age: 12}, "age"},
		{"too old", User{Name: "Ada", Age: 151}, "age"},
		{"name checked first", User{Name: "", Age: 5}, "name"},
		{"negative age", User{Name: "Ada", Age: -1}, "age"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateUser(tt.user)
			if tt.wantField == "" {
				if err != nil {
					t.Fatalf("ValidateUser(%+v) = %v, want nil", tt.user, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("ValidateUser(%+v) = nil, want a validation error for %q", tt.user, tt.wantField)
			}

			var ve *ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("error is %T, want *ValidationError", err)
			}
			if ve.Field != tt.wantField {
				t.Errorf("Field = %q, want %q", ve.Field, tt.wantField)
			}
			if ve.Message == "" {
				t.Error("Message is empty, want a human-readable explanation")
			}
			if !strings.Contains(err.Error(), tt.wantField) {
				t.Errorf("Error() = %q, want it to mention the field %q", err.Error(), tt.wantField)
			}
		})
	}
}
