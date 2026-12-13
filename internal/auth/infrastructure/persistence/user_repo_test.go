package persistence

import (
	"context"
	"fmt"
	"sync"
	"testing"

	authDomain "github.com/fn121/hayugawe/internal/auth/domain/auth"
	"github.com/fn121/hayugawe/internal/common/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type repoAdapter struct {
	name string
	repo authDomain.UserRepository
}

func createRepositories(t *testing.T) []repoAdapter {
	t.Helper()
	db, err := db.NewPGXConnectionPool()
	require.NoError(t, err)

	pgRepo, err := NewPostgresUserRepository(db)
	require.NoError(t, err)

	return []repoAdapter{
		{
			name: "InMemory",
			repo: NewInMemoryUserRepository(),
		},
		{
			name: "Postgres",
			repo: pgRepo,
		},
		// Adapter lain (misal: PostgreSQL) bisa ditambahkan di sini nanti
	}
}

func TestInMemoryUserRepository(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	adapters := createRepositories(t)

	for _, adapter := range adapters {
		t.Run(adapter.name, func(t *testing.T) {
			t.Parallel()
			repo := adapter.repo

			t.Run("successfully save and find user by ID and Email", func(t *testing.T) {
				t.Parallel()

				user, err := authDomain.NewUser("user-save-1", "budi.save@example.com", "hashed_secret")
				require.NoError(t, err)

				err = repo.Save(ctx, user)
				require.NoError(t, err)

				assertUserInRepo(t, repo, user)
			})

			t.Run("update existing user with same ID (upsert)", func(t *testing.T) {
				t.Parallel()

				user1, err := authDomain.NewUser("user-upsert-1", "budi.lama@example.com", "old_hash")
				require.NoError(t, err)
				require.NoError(t, repo.Save(ctx, user1))

				// Update email dan password dengan ID yang sama
				updatedUser, err := authDomain.NewUser("user-upsert-1", "budi.baru@example.com", "new_hash")
				require.NoError(t, err)
				require.NoError(t, repo.Save(ctx, updatedUser))

				// Pastikan data terbaru tersimpan dengan benar
				assertUserInRepo(t, repo, updatedUser)

				// Email lama seharusnya sudah terhapus dari index
				_, err = repo.FindByEmail(ctx, authDomain.Email("budi.lama@example.com"))
				assert.ErrorIs(t, err, authDomain.ErrUserNotFound)
			})

			t.Run("return ErrEmailAlreadyExists when saving different user with duplicate email", func(t *testing.T) {
				t.Parallel()

				user1, err := authDomain.NewUser("user-dup-1", "sama@example.com", "hash1")
				require.NoError(t, err)
				require.NoError(t, repo.Save(ctx, user1))

				user2, err := authDomain.NewUser("user-dup-2", "sama@example.com", "hash2")
				require.NoError(t, err)

				err = repo.Save(ctx, user2)
				assert.ErrorIs(t, err, authDomain.ErrEmailAlreadyExists)
			})

			t.Run("return ErrInvalidUser when saving nil user", func(t *testing.T) {
				t.Parallel()

				err := repo.Save(ctx, nil)
				assert.ErrorIs(t, err, authDomain.ErrInvalidUser)
			})

			t.Run("return ErrUserNotFound when user does not exist", func(t *testing.T) {
				t.Parallel()

				_, err := repo.FindByID(ctx, authDomain.UserID("tidak-ada"))
				assert.ErrorIs(t, err, authDomain.ErrUserNotFound)

				_, err = repo.FindByEmail(ctx, authDomain.Email("kosong@example.com"))
				assert.ErrorIs(t, err, authDomain.ErrUserNotFound)
			})

			t.Run("context canceled", func(t *testing.T) {
				t.Parallel()

				user, err := authDomain.NewUser("user-ctx-1", "test.ctx@example.com", "hash")
				require.NoError(t, err)

				canceledCtx, cancel := context.WithCancel(context.Background())
				cancel()

				assert.ErrorIs(t, repo.Save(canceledCtx, user), context.Canceled)

				_, err = repo.FindByID(canceledCtx, authDomain.UserID("user-ctx-1"))
				assert.ErrorIs(t, err, context.Canceled)

				_, err = repo.FindByEmail(canceledCtx, authDomain.Email("test.ctx@example.com"))
				assert.ErrorIs(t, err, context.Canceled)
			})

			t.Run("concurrency", func(t *testing.T) {
				t.Parallel()

				const workers = 50
				var wg sync.WaitGroup
				wg.Add(workers * 2)

				for i := 0; i < workers; i++ {
					go func(idx int) {
						defer wg.Done()
						id := fmt.Sprintf("conc-user-%d", idx)
						email := fmt.Sprintf("conc.user%d@example.com", idx)
						u, err := authDomain.NewUser(id, email, "secret")
						if assert.NoError(t, err) {
							assert.NoError(t, repo.Save(ctx, u))
						}
					}(i)

					go func(idx int) {
						defer wg.Done()
						id := authDomain.UserID(fmt.Sprintf("conc-user-%d", idx))
						_, err := repo.FindByID(ctx, id)
						if err != nil {
							assert.ErrorIs(t, err, authDomain.ErrUserNotFound)
						}
					}(i)
				}

				wg.Wait()
			})

		})
	}
}

func assertUserInRepo(t *testing.T, repo authDomain.UserRepository, expected *authDomain.User) {
	t.Helper()
	ctx := context.Background()

	foundByID, err := repo.FindByID(ctx, expected.ID())
	require.NoError(t, err)
	assert.Equal(t, expected.ID(), foundByID.ID())
	assert.Equal(t, expected.Email(), foundByID.Email())
	assert.Equal(t, expected.PasswordHash(), foundByID.PasswordHash())

	foundByEmail, err := repo.FindByEmail(ctx, expected.Email())
	require.NoError(t, err)
	assert.Equal(t, expected.ID(), foundByEmail.ID())
	assert.Equal(t, expected.Email(), foundByEmail.Email())
	assert.Equal(t, expected.PasswordHash(), foundByEmail.PasswordHash())
}
