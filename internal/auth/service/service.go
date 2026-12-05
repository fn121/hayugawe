package service

import (
	"log"
	"os"

	"github.com/fn121/hayugawe/internal/auth/application"
	"github.com/fn121/hayugawe/internal/auth/application/commands"
	"github.com/fn121/hayugawe/internal/auth/infrastructure/security/jwt"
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

func NewApplication() *application.Application{
	cfg := NewConfig()
	tokenGenerator := jwt.NewGenerator(cfg.JWTSecret)
	return &application.Application{
		Commands: application.Commands{
			Login: *commands.NewLoginHandler(tokenGenerator),
		},
	}
}