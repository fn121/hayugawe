package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	nethttpmiddleware "github.com/oapi-codegen/nethttp-middleware"
)

type contextKey string

const userKey contextKey = "user"

var (
	ErrMissingOrInvalidBearer = errors.New("invalid or missing bearer token")
	ErrUnsupportedScheme      = errors.New("unsupported security scheme")
	ErrUserNotInContext       = errors.New("failed to get user from context")
)

type AuthUser struct {
	ID string
}

type AuthMiddleware struct {
	jwtSecret []byte
	logger    *slog.Logger
}

func NewAuthMiddleware(jwtSecret []byte, logger *slog.Logger) *AuthMiddleware {
	return &AuthMiddleware{
		jwtSecret: jwtSecret,
		logger:    logger,
	}
}

// authenticateRequest mengekstrak header Authorization, memvalidasi JWT, dan mengembalikan AuthUser.
func (am *AuthMiddleware) authenticateRequest(r *http.Request) (*AuthUser, error) {
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return nil, ErrMissingOrInvalidBearer
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	user, err := validateAccessToken(am.jwtSecret, token)
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	return user, nil
}

// Handle digunakan sebagai standard net/http middleware.
func (am *AuthMiddleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := am.authenticateRequest(r)
		if err != nil {
			am.logger.Warn("authentication failed", "error", err)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// NewAuthFunc digunakan sebagai authenticator untuk oapi-codegen / kin-openapi validator middleware.
func (am *AuthMiddleware) NewAuthFunc() openapi3filter.AuthenticationFunc {
	return func(ctx context.Context, input *openapi3filter.AuthenticationInput) error {
		if input.SecuritySchemeName != "BearerAuth" {
			return fmt.Errorf("%w: %s", ErrUnsupportedScheme, input.SecuritySchemeName)
		}

		req := input.RequestValidationInput.Request
		user, err := am.authenticateRequest(req)
		if err != nil {
			am.logger.Warn("openapi authentication failed", "error", err)
			return err
		}

		*req = *req.WithContext(context.WithValue(req.Context(), userKey, user))
		return nil
	}
}

func (am *AuthMiddleware) Validator(spec  *openapi3.T) func(next http.Handler) http.Handler {
	validator := nethttpmiddleware.OapiRequestValidatorWithOptions(spec, &nethttpmiddleware.Options{
		Options: openapi3filter.Options{
			AuthenticationFunc: am.NewAuthFunc(),
		},
	})

	return validator
}

func GetUserFromCtx(ctx context.Context) (AuthUser, error) {
	user, ok := ctx.Value(userKey).(*AuthUser)
	if !ok || user == nil {
		return AuthUser{}, ErrUserNotInContext
	}
	return *user, nil
}
