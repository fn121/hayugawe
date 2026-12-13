package persistence

import (
	"context"
	"fmt"
	"sync"
	"testing"

	authDomain "github.com/fn121/hayugawe/internal/auth/domain/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInMemoryUserRepository_SaveAndFind(t *testing.T) {
	ctx := context.Background()

	t.Run("successfully save and find user by ID and Email", func(t *testing.T) {
		repo := NewInMemoryUserRepository()
		user, err := authDomain.NewUser("user-123", "budi@example.com", "hashed_secret")
		require.NoError(t, err)

		// Save user
		err = repo.Save(ctx, user)
		require.NoError(t, err)

		// FindByID
		foundByID, err := repo.FindByID(ctx, authDomain.UserID("user-123"))
		require.NoError(t, err)
		assert.Equal(t, user.ID(), foundByID.ID())
		assert.Equal(t, user.Email(), foundByID.Email())
		assert.Equal(t, user.PasswordHash(), foundByID.PasswordHash())

		// FindByEmail
		foundByEmail, err := repo.FindByEmail(ctx, authDomain.Email("budi@example.com"))
		require.NoError(t, err)
		assert.Equal(t, user.ID(), foundByEmail.ID())
		assert.Equal(t, user.Email(), foundByEmail.Email())
	})

	t.Run("update existing user with same ID (upsert)", func(t *testing.T) {
		repo := NewInMemoryUserRepository()
		user1, err := authDomain.NewUser("user-123", "budi@example.com", "old_hash")
		require.NoError(t, err)
		require.NoError(t, repo.Save(ctx, user1))

		// Buat struct baru dengan ID sama tapi password/email diperbarui
		updatedUser, err := authDomain.NewUser("user-123", "budi.baru@example.com", "new_hash")
		require.NoError(t, err)

		err = repo.Save(ctx, updatedUser)
		require.NoError(t, err)

		// Verifikasi data ter-update
		found, err := repo.FindByID(ctx, authDomain.UserID("user-123"))
		require.NoError(t, err)
		assert.Equal(t, authDomain.Email("budi.baru@example.com"), found.Email())
		assert.Equal(t, "new_hash", found.PasswordHash())

		// Email lama seharusnya sudah tidak ditemukan
		_, err = repo.FindByEmail(ctx, authDomain.Email("budi@example.com"))
		assert.ErrorIs(t, err, authDomain.ErrUserNotFound)
	})

	t.Run("return ErrEmailAlreadyExists when saving different user with duplicate email", func(t *testing.T) {
		repo := NewInMemoryUserRepository()
		user1, err := authDomain.NewUser("user-1", "sama@example.com", "hash1")
		require.NoError(t, err)
		require.NoError(t, repo.Save(ctx, user1))

		user2, err := authDomain.NewUser("user-2", "sama@example.com", "hash2")
		require.NoError(t, err)

		err = repo.Save(ctx, user2)
		assert.ErrorIs(t, err, authDomain.ErrEmailAlreadyExists)
	})

	t.Run("return ErrInvalidUser when saving nil user", func(t *testing.T) {
		repo := NewInMemoryUserRepository()

		err := repo.Save(ctx, nil)
		assert.ErrorIs(t, err, authDomain.ErrInvalidUser)
	})

	t.Run("return ErrUserNotFound when user does not exist", func(t *testing.T) {
		repo := NewInMemoryUserRepository()

		_, err := repo.FindByID(ctx, authDomain.UserID("tidak-ada"))
		assert.ErrorIs(t, err, authDomain.ErrUserNotFound)

		_, err = repo.FindByEmail(ctx, authDomain.Email("kosong@example.com"))
		assert.ErrorIs(t, err, authDomain.ErrUserNotFound)
	})
}


func TestInMemoryUserRepository_ContextCanceled(t *testing.T) {
	repo := NewInMemoryUserRepository()
	user, err := authDomain.NewUser("user-1", "test@example.com", "hash")
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Batalkan context sebelum operasi dijalankan

	assert.ErrorIs(t, repo.Save(ctx, user), context.Canceled)

	_, err = repo.FindByID(ctx, authDomain.UserID("user-1"))
	assert.ErrorIs(t, err, context.Canceled)

	_, err = repo.FindByEmail(ctx, authDomain.Email("test@example.com"))
	assert.ErrorIs(t, err, context.Canceled)
}

func TestInMemoryUserRepository_Concurrency(t *testing.T) {
	ctx := context.Background()
	repo := NewInMemoryUserRepository()

	const workers = 50
	var wg sync.WaitGroup
	wg.Add(workers * 2)

	// Simulasi read dan write secara bersamaan
	for i := 0; i < workers; i++ {
		go func(idx int) {
			defer wg.Done()
			id := fmt.Sprintf("user-%d", idx)
			email := fmt.Sprintf("user%d@example.com", idx)
			u, err := authDomain.NewUser(id, email, "secret")
			if assert.NoError(t, err) {
				assert.NoError(t, repo.Save(ctx, u))
			}
		}(i)

		go func(idx int) {
			defer wg.Done()
			id := authDomain.UserID(fmt.Sprintf("user-%d", idx))
			_, err := repo.FindByID(ctx, id)
			if err != nil {
				assert.ErrorIs(t, err, authDomain.ErrUserNotFound)
			}
		}(i)
	}

	wg.Wait()
}
