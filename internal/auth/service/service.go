package service

import (
	"log"
	"os"

	"github.com/fn121/hayugawe/internal/auth/application"
	"github.com/fn121/hayugawe/internal/auth/application/commands"
	"github.com/fn121/hayugawe/internal/auth/application/queries"
	"github.com/fn121/hayugawe/internal/auth/infrastructure/persistence"
	"github.com/fn121/hayugawe/internal/auth/infrastructure/security/hasher"
	"github.com/fn121/hayugawe/internal/auth/infrastructure/security/jwt"
	"github.com/fn121/hayugawe/internal/common/db"
)

type Config struct {
	JWTSecret string
}

func NewConfig() *Config {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("require env JWT_SECRET")
	}

	return &Config{
		JWTSecret: jwtSecret,
	}
}

func NewApplication() *application.Application {
	return newApplication()
}

// should mock external dependencies
func NewComponentTestApplication() *application.Application {
	return newApplication()
}

func newApplication() *application.Application{
	cfg := NewConfig()
	tokenGenerator := jwt.NewGenerator(cfg.JWTSecret)
	hasher := hasher.NewPasswordHasher()
	pool, errPGXPool := db.NewPGXConnectionPool()
	if errPGXPool != nil {
		panic(errPGXPool)
	}

	repo, errCreateRepo := persistence.NewPostgresUserRepository(pool)
	if errCreateRepo != nil {
		panic(errCreateRepo)
	}

	return &application.Application{
		Commands: application.Commands{
			Login: *commands.NewLoginHandler(repo, tokenGenerator, hasher),
			Register: *commands.NewRegisterHandler(repo, hasher),
		},
		Queries: application.Queries{
			Profile: *queries.NewProfileQueryHandler(repo),
		},
	}
}