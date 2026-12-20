package jwt

import (
	"context"
	"time"

	"github.com/fn121/hayugawe/internal/auth/application/ports"
	jwtlib "github.com/golang-jwt/jwt/v5"
)

type Generator struct {
    secret []byte
}

func NewGenerator(secret string) *Generator {
    return &Generator{
        secret: []byte(secret),
    }
}

func (g *Generator) GenerateAccessToken(
    ctx context.Context,
    claims ports.AccessTokenClaims,
    expiresAt time.Time,
) (string, error) {

    now := time.Now()

    jwtClaims := jwtlib.MapClaims{
        "sub":   claims.UserID,
        "roles": claims.Roles,
        "iat":   now.Unix(),
        "exp":   expiresAt.Unix(),
    }

    token := jwtlib.NewWithClaims(
        jwtlib.SigningMethodHS256,
        jwtClaims,
    )

    return token.SignedString(g.secret)
}