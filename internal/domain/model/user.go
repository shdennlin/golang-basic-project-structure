package model

import (
	"time"

	"github.com/google/uuid"
	valueobject "github.com/shdennlin/golang-basic-project-structure/internal/domain/value_object"
)

// User represents a user entity
type User struct {
	ID          uuid.UUID
	Email       *valueobject.Email
	Name        string
	Password    *valueobject.Password
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
	LastLoginAt *time.Time
}

// NewUser creates a new User
func NewUser(email, name, password string) (*User, error) {
	// Validate and create email
	emailVO, err := valueobject.NewEmail(email)
	if err != nil {
		return nil, err
	}

	// Validate name
	if len(name) < 2 || len(name) > 100 {
		return nil, ErrInvalidName
	}

	// Create password hash
	passwordVO, err := valueobject.NewPasswordFromPlaintext(password)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	return &User{
		ID:        uuid.New(),
		Email:     emailVO,
		Name:      name,
		Password:  passwordVO,
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// UpdatePassword updates the user's password
func (u *User) UpdatePassword(newPassword string) error {
	passwordVO, err := valueobject.NewPasswordFromPlaintext(newPassword)
	if err != nil {
		return err
	}
	u.Password = passwordVO
	u.UpdatedAt = time.Now()
	return nil
}

// Deactivate marks the user as inactive
func (u *User) Deactivate() {
	u.IsActive = false
	u.UpdatedAt = time.Now()
}

// Activate marks the user as active
func (u *User) Activate() {
	u.IsActive = true
	u.UpdatedAt = time.Now()
}

// UpdateName updates the user's name
func (u *User) UpdateName(name string) error {
	if len(name) < 2 || len(name) > 100 {
		return ErrInvalidName
	}
	u.Name = name
	u.UpdatedAt = time.Now()
	return nil
}

// RecordLogin records the user's login time
func (u *User) RecordLogin() {
	now := time.Now()
	u.LastLoginAt = &now
	u.UpdatedAt = now
}

// VerifyPassword verifies the provided password
func (u *User) VerifyPassword(password string) bool {
	return u.Password.Verify(password)
}
