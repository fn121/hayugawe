package persistence

import (
	"context"
	"errors"
	"fmt"

	"github.com/fn121/hayugawe/internal/auth/domain/auth"
	db "github.com/fn121/hayugawe/internal/auth/infrastructure/persistence/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	// Sesuaikan import path dengan module kamu
)

type PostgresUserRepository struct {
	q *db.Queries
}

func NewUserRepository(dbtx db.DBTX) *PostgresUserRepository {
	return &PostgresUserRepository{
		q: db.New(dbtx),
	}
}


func NewPostgresUserRepository(pgxPool *pgxpool.Pool) (repo *PostgresUserRepository, err error) {
	return &PostgresUserRepository{
		q: db.New(pgxPool),
	}, nil
}


func (r *PostgresUserRepository) FindByID(ctx context.Context, userID auth.UserID) (*auth.User, error) {
	row, err := r.q.GetUserByID(ctx, userID.String())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, auth.ErrUserNotFound
		}
		return nil, err
	}

	return toDomainUser(row)
}

func (r *PostgresUserRepository) FindByEmail(ctx context.Context, email auth.Email) (*auth.User, error) {
	row, err := r.q.GetUserByEmail(ctx, email.String())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, auth.ErrUserNotFound
		}
		return nil, err
	}

	return toDomainUser(row)
}

func (r *PostgresUserRepository) Save(ctx context.Context, user *auth.User) error {
	if user == nil {
		return auth.ErrInvalidUser
	}

	err := r.q.SaveUser(ctx, db.SaveUserParams{
		ID:           user.ID().String(),
		Email:        user.Email().String(),
		PasswordHash: user.PasswordHash(),
		CreatedAt:    user.CreatedAt(),
		UpdatedAt:    user.UpdatedAt(),
	})
	if err != nil {
		// Tangkap error unique constraint dari PostgreSQL (kode 23505)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return auth.ErrEmailAlreadyExists
		}
		return err
	}

	return nil
}

// Helper untuk memetakan model database sqlc ke entity domain auth.User
func toDomainUser(row db.User) (*auth.User, error) {
	u, err := auth.BuildUser(
		row.ID,
		row.Email,
		row.PasswordHash,
		row.CreatedAt,
		row.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to convert user db to domain: %w", err)
	}

	return u, nil
}
