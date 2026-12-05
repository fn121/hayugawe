package ports

import (
	"context"
	"time"
)

type AccessTokenClaims struct {
    UserID string
    Roles  []string
}

type TokenGenerator interface {
    GenerateAccessToken(
        ctx context.Context,
        claims AccessTokenClaims,
        expiresAt time.Time,
    ) (string, error)
}