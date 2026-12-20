package commands

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/fn121/hayugawe/internal/auth/application/ports"
	"github.com/fn121/hayugawe/internal/auth/domain/auth"
	"github.com/google/uuid"
)

var (
	ErrPasswordMismatch = errors.New("password mismatch")
)

type RegisterHandler struct {
	repo auth.UserRepository
	hasher ports.PasswordHasher
}

func NewRegisterHandler(repo auth.UserRepository, hasher ports.PasswordHasher  ) *RegisterHandler {
	if repo == nil { panic("nil user repository") }
	if hasher == nil { panic("nil hasher") }
    return &RegisterHandler{
		repo: repo,
		hasher: hasher,
	}
}

type RegisterResult struct {
    UserID auth.UserID
}

type RegisterCommand struct {
	Email string
	Password string
	ConfirmPassword string
}

func (h *RegisterHandler) Handle(
    ctx context.Context,
    cmd RegisterCommand,
) (*RegisterResult, error) {
	// dapat data user input (email, password, confirm_password)
	cmd.Password = strings.TrimSpace(cmd.Password)
	cmd.ConfirmPassword = strings.TrimSpace(cmd.ConfirmPassword)

	if cmd.Password == "" || cmd.ConfirmPassword == "" {
		return nil, auth.ErrInvalidPassword
	}

	// check is password match
	if cmd.Password != cmd.ConfirmPassword {
		return nil, ErrPasswordMismatch
	}

	// hash password
	hashedPassword, errHashPassword := h.hasher.Hash(cmd.Password)
	if errHashPassword != nil {
		return nil, fmt.Errorf("failed to hash password: %w", errHashPassword)
	}

	// create new user
	user, errCreateUser := auth.NewUser(uuid.NewString(), cmd.Email, hashedPassword)
	if errCreateUser != nil {
		return nil, fmt.Errorf("failed to register user: %w", errCreateUser)
	}

	// save user
	errSaveUser := h.repo.Save(ctx, user)
	if errSaveUser != nil {
		return nil,fmt.Errorf("failed to save user to db: %w", errSaveUser)
	}

	return &RegisterResult{UserID: user.ID()}, nil
}