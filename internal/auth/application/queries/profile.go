package queries

import (
	"context"
	"time"

	"github.com/fn121/hayugawe/internal/auth/domain/auth"
)

type UserDTO struct {
	UserID auth.UserID
	Email auth.Email
	CreatedAt time.Time
	UpdatedAt time.Time
}

// return profile
type ProfileQueryHandler struct{
	readModel auth.UserRepository
}

func NewProfileQueryHandler(readModel auth.UserRepository) *ProfileQueryHandler {
	return &ProfileQueryHandler{
		readModel: readModel,
	}
}

func (q ProfileQueryHandler) Handle(ctx context.Context, userID auth.UserID) (*UserDTO, error ){
	uDomain, errGetUser := q.readModel.FindByID(ctx, userID)
	if errGetUser != nil {
		return nil, auth.ErrUserNotFound
	}
	
	return &UserDTO{
		UserID: uDomain.ID(),
		Email: uDomain.Email(),
		CreatedAt: uDomain.CreatedAt(),
		UpdatedAt: uDomain.UpdatedAt(),
	}, nil
}