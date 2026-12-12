package auth

import (
	"net/mail"
	"strings"
)

type Email string

func (e Email) Validate() error {
	emailStr := strings.TrimSpace(string(e))
	if emailStr == "" {
		return ErrInvalidEmail
	}

	// Validasi format email menggunakan standard library
	addr, err := mail.ParseAddress(emailStr); 
	if err != nil {
		return ErrInvalidEmail
	}

	if addr.Address != emailStr {
		return ErrInvalidEmail
	}

	return nil
}