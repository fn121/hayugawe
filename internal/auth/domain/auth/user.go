package auth

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/fn121/hayugawe/internal/common/clock"
)

type UserID string
func (id UserID) String() string {return string(id)}

type Password string
func (p Password) String() string {return string(p)}
func (p *Password) Clean() {*p = Password(strings.TrimSpace(p.String()))}
func (p Password) Validate() error {
	if strings.TrimSpace(p.String()) == "" {return ErrInvalidPassword}
	return nil
}

var (
	ErrInvalidUserID = errors.New("invalid user id")
	ErrInvalidEmail = errors.New("invalid email format")
	ErrInvalidPasswordHash = errors.New("invalid password hash")
	ErrInvalidUser = errors.New("invalid user")
	ErrInvalidPassword = errors.New("invalid password")

	ErrUserNotFound = errors.New("user not found")
	ErrEmailAlreadyExists = errors.New("email already exists")

)

type User struct {
	id UserID
	email Email
	passwordHash string

	createdAt time.Time
	updatedAt time.Time
}

func (u User) ID() UserID {return u.id}
func (u User) Email() Email {return u.email}
func (u User) PasswordHash() string {return u.passwordHash}
func (u User) CreatedAt() time.Time {return u.createdAt}
func (u User) UpdatedAt() time.Time {return u.updatedAt}

func (u User) Validate() error {
	if u.id == "" { return ErrInvalidUserID }
	if err := u.email.Validate(); err != nil { return err }
	if u.passwordHash == "" {return ErrInvalidPasswordHash}
	
	return nil
}

func (u *User) Clean() {
	u.id = UserID(strings.TrimSpace(string(u.id)))
	u.email = Email(strings.TrimSpace(string(u.email)))
	u.passwordHash = string(strings.TrimSpace(string(u.passwordHash)))
}

func NewUser(id string, email string, passwordHash string) (*User, error) {
	now := clock.Now()
	return BuildUser(id, email, passwordHash, now, now)
}

func BuildUser(id string, email string, passwordHash string, createdAt, updatedAt time.Time) (*User, error) {
	u := User{
		id: UserID(id),
		email: Email(email),
		passwordHash: passwordHash,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}

	u.Clean()
	errValidation := u.Validate()
	if errValidation != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidUser, errValidation)
	}

	return &u, nil
}