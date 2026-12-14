package auth_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/fn121/hayugawe/internal/auth/common/auth"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	nethttpmiddleware "github.com/oapi-codegen/nethttp-middleware"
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

func TestAuthMiddleware_NewAuthFunc(t *testing.T) {
	secretKey := []byte("avalidtoken")
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	authMW := auth.NewAuthMiddleware(secretKey, logger)

	invalidSigToken := generateTestToken(t, []byte("wrong-secret-key"), time.Now().Add(time.Hour))
	expiredToken := generateTestToken(t, secretKey, time.Now().Add(-time.Hour))
	validToken := generateTestToken(t, secretKey, time.Now().Add(15*time.Minute))

	// Buat minimal OpenAPI spec di memory agar test tetap terisolasi di package auth
	specYAML := `
openapi: 3.0.0
info:
  title: Test API
  version: 1.0.0
components:
  securitySchemes:
    BearerAuth:
      type: http
      scheme: bearer
    OtherAuth:
      type: apiKey
      in: header
      name: X-API-Key
paths:
  /secret:
    get:
      security:
        - BearerAuth: []
      responses:
        "200":
          description: OK
  /unsupported:
    get:
      security:
        - OtherAuth: []
      responses:
        "200":
          description: OK
`
	doc, err := openapi3.NewLoader().LoadFromData([]byte(specYAML))
	require.NoError(t, err)
	require.NoError(t, doc.Validate(context.Background()))

	validatorMW := nethttpmiddleware.OapiRequestValidatorWithOptions(doc, &nethttpmiddleware.Options{
		Options: openapi3filter.Options{
			AuthenticationFunc: authMW.NewAuthFunc(),
		},
		ErrorHandler: func(w http.ResponseWriter, message string, statusCode int) {
			http.Error(w, message, statusCode)
		},
	})

	tests := []struct {
		name           string
		path           string
		headerKey      string
		headerValue    string
		expectNextCall bool
		expectedStatus int
		expectedUserID string
	}{
		{
			name:           "token not provided",
			path:           "/secret",
			expectNextCall: false,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "format not bearer",
			path:           "/secret",
			headerKey:      "Authorization",
			headerValue:    "Basic dXNlcjpwYXNz",
			expectNextCall: false,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "token signature invalid",
			path:           "/secret",
			headerKey:      "Authorization",
			headerValue:    "Bearer " + invalidSigToken,
			expectNextCall: false,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "token expired",
			path:           "/secret",
			headerKey:      "Authorization",
			headerValue:    "Bearer " + expiredToken,
			expectNextCall: false,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "unsupported security scheme",
			path:           "/unsupported",
			headerKey:      "X-API-Key",
			headerValue:    "some-key",
			expectNextCall: false,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "token valid should pass and inject user to context",
			path:           "/secret",
			headerKey:      "Authorization",
			headerValue:    "Bearer " + validToken,
			expectNextCall: true,
			expectedStatus: http.StatusOK,
			expectedUserID: "valid-user-id",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			nextCalled := false
			var capturedUser auth.AuthUser
			var ctxErr error

			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				nextCalled = true
				capturedUser, ctxErr = auth.GetUserFromCtx(r.Context())
				w.WriteHeader(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			if tc.headerKey != "" {
				req.Header.Set(tc.headerKey, tc.headerValue)
			}

			rec := httptest.NewRecorder()
			validatorMW(next).ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Equal(t, tc.expectNextCall, nextCalled)

			if tc.expectNextCall {
				require.NoError(t, ctxErr)
				assert.Equal(t, tc.expectedUserID, capturedUser.ID)
			}
		})
	}
}