package config

import "os"

type Config struct {
	JWTSecret string
}

func New() Config {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		panic("require env JWT_SECRET")
	}

	return Config{
		JWTSecret: jwtSecret,
	}
}