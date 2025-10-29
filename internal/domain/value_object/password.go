package valueobject

import (
	"fmt"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

// Password represents a password value object
type Password struct {
	hash string
}

const (
	minPasswordLength = 8
	bcryptCost        = 12
)

// NewPasswordFromPlaintext creates a new Password from plaintext
func NewPasswordFromPlaintext(plaintext string) (*Password, error) {
	// Validate password strength
	if err := validatePassword(plaintext); err != nil {
		return nil, err
	}

	// Hash the password
	hash, err := bcrypt.GenerateFromPassword([]byte(plaintext), bcryptCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	return &Password{hash: string(hash)}, nil
}

// NewPasswordFromHash creates a Password from an existing hash
func NewPasswordFromHash(hash string) *Password {
	return &Password{hash: hash}
}

// Hash returns the password hash
func (p *Password) Hash() string {
	return p.hash
}

// Verify checks if the plaintext password matches the hash
func (p *Password) Verify(plaintext string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(p.hash), []byte(plaintext))
	return err == nil
}

// validatePassword validates password strength
func validatePassword(password string) error {
	if len(password) < minPasswordLength {
		return fmt.Errorf("password must be at least %d characters long", minPasswordLength)
	}

	var (
		hasUpper   bool
		hasLower   bool
		hasNumber  bool
		hasSpecial bool
	)

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	if !hasUpper {
		return fmt.Errorf("password must contain at least one uppercase letter")
	}
	if !hasLower {
		return fmt.Errorf("password must contain at least one lowercase letter")
	}
	if !hasNumber {
		return fmt.Errorf("password must contain at least one number")
	}
	if !hasSpecial {
		return fmt.Errorf("password must contain at least one special character")
	}

	return nil
}
