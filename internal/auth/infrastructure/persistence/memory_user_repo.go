package persistence

import (
	"context"
	"errors"
	"sync"

	authDomain "github.com/fn121/hayugawe/internal/auth/domain/auth"
)

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrEmailAlreadyExists = errors.New("email already exists")
)

type InMemoryUserRepository struct {
	mu    sync.RWMutex
	users map[authDomain.UserID]*authDomain.User
}

func NewInMemoryUserRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{
		users: make(map[authDomain.UserID]*authDomain.User),
	}
}

func (r *InMemoryUserRepository) FindByID(ctx context.Context, userID authDomain.UserID) (*authDomain.User, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.users[userID]
	if !exists {
		return nil, ErrUserNotFound
	}

	// Return copy agar mutasi di luar repo tidak mengubah data di dalam map
	userCopy := *user
	return &userCopy, nil
}

func (r *InMemoryUserRepository) FindByEmail(ctx context.Context, email authDomain.Email) (*authDomain.User, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, user := range r.users {
		if user.Email() == email {
			userCopy := *user
			return &userCopy, nil
		}
	}

	return nil, ErrUserNotFound
}

func (r *InMemoryUserRepository) Save(ctx context.Context, user *authDomain.User) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if user == nil {
		return authDomain.ErrInvalidUser
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Cek duplikasi email untuk userID yang berbeda
	for id, existingUser := range r.users {
		if existingUser.Email() == user.Email() && id != user.ID() {
			return ErrEmailAlreadyExists
		}
	}

	// Simpan copy dari struct User
	userCopy := *user
	r.users[user.ID()] = &userCopy
	return nil
}
