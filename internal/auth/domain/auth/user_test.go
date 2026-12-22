package auth_test

import (
	"testing"

	"github.com/fn121/hayugawe/internal/auth/domain/auth"
	"github.com/fn121/hayugawe/internal/common/clock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewUser(t *testing.T) {
	tests := []struct {
		name        string
		id          string
		email       string
		passwordHash	string
		wantID      auth.UserID
		wantEmail   auth.Email
		wantPasswordHash   string
		expectedErr error
	}{
		{
			name:        "success create valid user",
			id:          "user-123",
			email:       "budi@example.com",
			passwordHash:       "secret123",
			wantID:      auth.UserID("user-123"),
			wantEmail:   auth.Email("budi@example.com"),
			wantPasswordHash: "secret123",
			expectedErr: nil,
		},
		{
			name:        "success trim whitespace on valid input",
			id:          "  user-123  ",
			email:       "  budi@example.com  ",
			passwordHash:       "  secret123  ",
			wantID:      auth.UserID("user-123"),
			wantEmail:   auth.Email("budi@example.com"),
			wantPasswordHash: "secret123",
			expectedErr: nil,
		},
		{
			name:        "fail when id is empty",
			id:          "",
			email:       "budi@example.com",
			expectedErr: auth.ErrInvalidUserID,
		},
		{
			name:        "fail when id is only whitespace",
			id:          "   ",
			email:       "budi@example.com",
			expectedErr: auth.ErrInvalidUserID,
		},
		{
			name:        "fail when passwordhash is invalid",
			passwordHash:"",
			email:       "budi@example.com",
			expectedErr: auth.ErrInvalidUserID,
		},
		{
			name:        "fail when email is empty",
			id:          "user-123",
			email:       "",
			expectedErr: auth.ErrInvalidEmail,
		},
		{
			name:        "fail when email missing @ symbol",
			id:          "user-123",
			email:       "https://example.com",
			expectedErr: auth.ErrInvalidEmail,
		},
		{
			name:        "fail when email missing domain",
			id:          "user-123",
			email:       "budi@",
			expectedErr: auth.ErrInvalidEmail,
		},
		{
			name:        "fail when email missing local part",
			id:          "user-123",
			email:       "@example.com",
			expectedErr: auth.ErrInvalidEmail,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := clock.Now().UTC()
			user, err := auth.NewUser(tt.id, tt.email, tt.passwordHash)
			after := clock.Now().UTC()

			if tt.expectedErr != nil {
				require.Error(t, err)
				assert.Nil(t, user)
				assert.ErrorIs(t, err, auth.ErrInvalidUser)
				assert.ErrorIs(t, err, tt.expectedErr)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, user)

			assert.Equal(t, tt.wantID, user.ID())
			assert.Equal(t, tt.wantEmail, user.Email())
			assert.Equal(t, tt.wantPasswordHash, user.PasswordHash())

			// Verifikasi timestamp createdAt & updatedAt
			assert.False(t, user.CreatedAt().IsZero(), "createdAt should not be zero")
			assert.WithinRange(t, user.CreatedAt(), before, after)
			assert.Equal(t, user.CreatedAt(), user.UpdatedAt(), "createdAt and updatedAt should be identical on creation")
		})
	}
}