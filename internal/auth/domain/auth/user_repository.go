package auth

import "context"

type UserRepository interface {
	FindByID(ctx context.Context, userID UserID) (*User, error)
	FindByEmail(ctx context.Context, email Email) (*User, error)
	Save(ctx context.Context, user *User) error
}