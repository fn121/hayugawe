package hasher

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type PasswordHasher struct {}

func NewPasswordHasher() *PasswordHasher {
	return &PasswordHasher{}
}

// HashPassword generates a bcrypt hash from a plain-text password.
func (ph *PasswordHasher) Hash(password string) (string, error) {
	// Cost 12 is recommended for modern hardware; bcrypt.DefaultCost is 10.
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// CheckPassword compares a plain-text password against a stored bcrypt hash.
func (ph *PasswordHasher) Verify(password, hash string) (bool, error) {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}