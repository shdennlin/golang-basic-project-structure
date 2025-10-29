package valueobject

import (
	"fmt"
	"regexp"
	"strings"
)

// Email represents an email address value object
type Email struct {
	value string
}

// emailRegex is a basic email validation regex
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// NewEmail creates a new Email value object
func NewEmail(email string) (*Email, error) {
	// Normalize to lowercase
	normalized := strings.ToLower(strings.TrimSpace(email))

	// Validate format
	if !emailRegex.MatchString(normalized) {
		return nil, fmt.Errorf("invalid email format: %s", email)
	}

	return &Email{value: normalized}, nil
}

// String returns the email address as a string
func (e *Email) String() string {
	return e.value
}

// Value returns the email value
func (e *Email) Value() string {
	return e.value
}

// Domain extracts the domain portion of the email
func (e *Email) Domain() string {
	parts := strings.Split(e.value, "@")
	if len(parts) == 2 {
		return parts[1]
	}
	return ""
}

// LocalPart extracts the local part of the email (before @)
func (e *Email) LocalPart() string {
	parts := strings.Split(e.value, "@")
	if len(parts) == 2 {
		return parts[0]
	}
	return ""
}

// Equals checks if two emails are equal
func (e *Email) Equals(other *Email) bool {
	return e.value == other.value
}
