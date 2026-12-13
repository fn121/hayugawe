package commands

import (
	"context"
	"errors"
	"time"

	"github.com/fn121/hayugawe/internal/auth/application/ports"
	"github.com/fn121/hayugawe/internal/auth/domain/auth"
)

var (
    ErrWrongEmailOrPassword = errors.New("wrong email or password")
)

type LoginHandler struct {
    repo auth.UserRepository
    tokenGenerator ports.TokenGenerator
    hasher ports.PasswordHasher
}

func NewLoginHandler(
    repo auth.UserRepository,
    tokenGenerator ports.TokenGenerator,
    hasher ports.PasswordHasher,
) *LoginHandler {
    return &LoginHandler{
        repo: repo,
        tokenGenerator: tokenGenerator,
        hasher: hasher,
    }
}

type LoginResult struct {
    AccessToken string
    ExpiresAt   time.Time
}

type LoginCommand struct {
    Email auth.Email
    Password auth.Password
}

func (h *LoginHandler) Handle(
    ctx context.Context,
    cmd LoginCommand,
) (*LoginResult, error) {
    // find user with given email
    user, errFindUser := h.repo.FindByEmail(ctx, cmd.Email)
    if errFindUser != nil { return nil, ErrWrongEmailOrPassword} 
    // isi di sini

    // verify the password
    ok, errVerifyPassword := h.hasher.Verify(cmd.Password.String(), user.PasswordHash())
    if errVerifyPassword != nil {
        return nil, errVerifyPassword
    }

    if !ok {
        return nil, ErrWrongEmailOrPassword
    }


    // 3. Tentukan expiry. @TODO make it in config
    expiresAt := time.Now().Add(15 * time.Minute)

    // 4. Generate access token
    accessToken, err := h.tokenGenerator.GenerateAccessToken(
        ctx,
        ports.AccessTokenClaims{
            UserID: user.ID().String(),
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