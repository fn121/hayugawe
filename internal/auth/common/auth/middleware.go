package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
)

type contextKey string
const userKey contextKey = "user"

type AuthUser struct {
	ID string
}

type AuthMiddleware struct {
	jwtSecret []byte
	logger *slog.Logger
}

func NewAuthMiddleware(jwtSecret []byte, logger *slog.Logger) *AuthMiddleware {
	return &AuthMiddleware{
		jwtSecret: jwtSecret,
		logger: logger,
		
	}
}

func (am *AuthMiddleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")

		// check format
		if !strings.HasPrefix(authHeader, "Bearer ") {
			am.logger.Warn("authentication fail: invalid bearer format: "+authHeader)
			
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		// get token
		token := strings.TrimPrefix(authHeader, "Bearer ")

		// get user from token
		user, err := validateAccessToken(am.jwtSecret, token)
		if err != nil {
			am.logger.Warn(fmt.Sprintf("invalid token: %s: %v", token, err))
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetUserFromCtx(ctx context.Context) (AuthUser, error) {
	user, ok := ctx.Value(userKey).(AuthUser)

	if !ok {
		return AuthUser{}, errors.New("failed to get user form context")
	}

	return user, nil
}
