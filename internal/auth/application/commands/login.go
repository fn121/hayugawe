package commands

import (
	"context"
	"time"

	"github.com/fn121/hayugawe/internal/auth/application/ports"
	"github.com/google/uuid"
)

type LoginHandler struct {
    tokenGenerator ports.TokenGenerator
}

func NewLoginHandler(
    tokenGenerator ports.TokenGenerator,
) *LoginHandler {
    return &LoginHandler{
        tokenGenerator: tokenGenerator,
    }
}

type LoginResult struct {
    AccessToken string
    ExpiresAt   time.Time
}

type LoginCommand struct {

}

func (h *LoginHandler) Handle(
    ctx context.Context,
    cmd LoginCommand,
) (*LoginResult, error) {

    // 3. Tentukan expiry. @TODO make it in config
    expiresAt := time.Now().Add(15 * time.Minute)

    // 4. Generate access token
    accessToken, err := h.tokenGenerator.GenerateAccessToken(
        ctx,
        ports.AccessTokenClaims{
            UserID: uuid.NewString(),
        },
        expiresAt,
    )
    if err != nil {
        return nil, err
    }

    return &LoginResult{
        AccessToken: accessToken,
        ExpiresAt:   expiresAt,
    }, nil
}