package auth_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/fn121/hayugawe/internal/auth/common/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Helper untuk membuat token JWT (sesuaikan struktur claims dengan implementasimu)
func generateTestToken(t *testing.T, secret []byte, exp time.Time) string {
	t.Helper()
	// exp = iss + ttl. iss = exp - ttl. ttl = exp-iss
	signedToken, err := auth.GenereateAccessToken(secret, exp, time.Hour * 0,  "valid-user-id")
	require.NoError(t, err)
	return signedToken
}

func TestAuthMiddleware_Handle(t *testing.T) {
	secretKey := []byte("avalidtoken")
	opts := &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}
	handler := slog.NewJSONHandler(os.Stdout, opts)
	logger := slog.New(handler)

	authMW := auth.NewAuthMiddleware([]byte((secretKey)), logger)

	invalidSigToken := generateTestToken(t, []byte("wrong-secret-key"), time.Now().Add(time.Hour))
	expiredToken := generateTestToken(t, secretKey, time.Now().Add(-time.Hour))
	validToken := generateTestToken(t, secretKey, time.Now().Add(time.Minute * 15))

	tests := []struct {
		name       string
		authHeader string
		expectNextCall bool
		expectedStatus int
	}{
		{
			name:       "token not provided",
			authHeader: "",
			expectNextCall: false,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:       "format not bearer",
			authHeader: "Basic dXNlcjpwYXNz",
			expectNextCall: false,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:       "token signature invalid",
			authHeader: "Bearer " + invalidSigToken,
			expectNextCall: false,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:       "token expired",
			authHeader: "Bearer " + expiredToken,
			expectNextCall: false,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:       "token valid should pass",
			authHeader: "Bearer " + validToken,
			expectNextCall: true,
			expectedStatus: http.StatusOK,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			nextCalled := false
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				t.Log("lorem ipsum")
				nextCalled = true
				w.WriteHeader(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/secret", nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}

			rec := httptest.NewRecorder()
			handler := authMW.Handle(next)
			handler.ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Equal(t, tc.expectNextCall, nextCalled)
		})
	}
}