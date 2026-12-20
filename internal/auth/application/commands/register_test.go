package commands_test

import (
	"context"
	"errors"
	"testing"

	"github.com/fn121/hayugawe/internal/auth/application/commands"
	"github.com/fn121/hayugawe/internal/auth/domain/auth"
)

// --- Stubs / Fakes untuk Testing ---

type stubPasswordHasher struct {
	hashFn func(password string) (string, error)
}

func (s *stubPasswordHasher) Hash(password string) (string, error) {
	if s.hashFn != nil {
		return s.hashFn(password)
	}
	return "hashed_" + password, nil
}

func (s *stubPasswordHasher) Verify(plainPassword, hashedPassword string) (bool, error){return false, nil}


type stubUserRepository struct {
	users  map[string]*auth.User
	saveFn func(ctx context.Context, user *auth.User) error
}

func newStubUserRepo() *stubUserRepository {
	return &stubUserRepository{
		users: make(map[string]*auth.User),
	}
}

func (r *stubUserRepository) Save(ctx context.Context, user *auth.User) error {
	if r.saveFn != nil {
		return r.saveFn(ctx, user)
	}
	r.users[user.Email().String()] = user
	return nil
}

func (r *stubUserRepository) FindByID(ctx context.Context, id auth.UserID) (*auth.User, error) {
	for _, u := range r.users {
		if u.ID() == id {
			return u, nil
		}
	}
	return nil, errors.New("user not found")
}

func (r *stubUserRepository) FindByEmail(ctx context.Context, email auth.Email) (*auth.User, error) {
	u, ok := r.users[email.String()]
	if !ok {
		return nil, errors.New("user not found")
	}
	return u, nil
}

// --- Unit Tests ---

func TestRegisterHandler_Handle(t *testing.T) {
	t.Parallel()

	errDummyHash := errors.New("hashing service down")
	errDummyRepo := errors.New("db connection error")

	tests := []struct {
		name      string
		cmd       commands.RegisterCommand
		setup     func(repo *stubUserRepository, hasher *stubPasswordHasher)
		wantErr   error
		expectErr bool
	}{
		{
			name: "sukses registrasi user baru",
			cmd: commands.RegisterCommand{
				Email:           "budi@example.com",
				Password:        "Rahasia123!",
				ConfirmPassword: "Rahasia123!",
			},
			expectErr: false,
		},
		{
			name: "gagal karena password dan confirm password tidak cocok",
			cmd: commands.RegisterCommand{
				Email:           "budi@example.com",
				Password:        "Rahasia123!",
				ConfirmPassword: "BedaPassword!",
			},
			wantErr:   commands.ErrPasswordMismatch,
			expectErr: true,
		},
		{
			name: "gagal karena password kosong",
			cmd: commands.RegisterCommand{
				Email:           "budi@example.com",
				Password:        "",
				ConfirmPassword: "",
			},
			wantErr:   auth.ErrInvalidPassword,
			expectErr: true,
		},
		{
			name: "gagal karena format email tidak valid",
			cmd: commands.RegisterCommand{
				Email:           "bukan-email-valid",
				Password:        "Rahasia123!",
				ConfirmPassword: "Rahasia123!",
			},
			expectErr: true,
		},
		{
			name: "gagal saat proses hashing password error",
			cmd: commands.RegisterCommand{
				Email:           "budi@example.com",
				Password:        "Rahasia123!",
				ConfirmPassword: "Rahasia123!",
			},
			setup: func(repo *stubUserRepository, hasher *stubPasswordHasher) {
				hasher.hashFn = func(password string) (string, error) {
					return "", errDummyHash
				}
			},
			wantErr:   errDummyHash,
			expectErr: true,
		},
		{
			name: "gagal saat menyimpan user ke repository",
			cmd: commands.RegisterCommand{
				Email:           "budi@example.com",
				Password:        "Rahasia123!",
				ConfirmPassword: "Rahasia123!",
			},
			setup: func(repo *stubUserRepository, hasher *stubPasswordHasher) {
				repo.saveFn = func(ctx context.Context, user *auth.User) error {
					return errDummyRepo
				}
			},
			wantErr:   errDummyRepo,
			expectErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			repo := newStubUserRepo()
			hasher := &stubPasswordHasher{}

			if tc.setup != nil {
				tc.setup(repo, hasher)
			}

			handler := commands.NewRegisterHandler(repo, hasher)
			res, err := handler.Handle(context.Background(), tc.cmd)

			if tc.expectErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
					t.Errorf("expected error %v, got %v", tc.wantErr, err)
				}
				if res != nil {
					t.Errorf("expected nil result on error, got %+v", res)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res == nil || res.UserID == "" {
				t.Fatalf("expected valid UserID in result, got %+v", res)
			}

			// Pastikan user benar-benar tersimpan di repo dengan password yang sudah di-hash
			savedUser, ok := repo.users[tc.cmd.Email]
			if !ok {
				t.Fatalf("expected user with email %s to be saved in repo", tc.cmd.Email)
			}
			if savedUser.ID() != res.UserID {
				t.Errorf("saved user ID %s != returned UserID %s", savedUser.ID(), res.UserID)
			}
			if savedUser.PasswordHash() != "hashed_"+tc.cmd.Password {
				t.Errorf("expected hashed password, got %s", savedUser.PasswordHash())
			}
		})
	}
}
