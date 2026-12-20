package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type CustomClaims struct {
	jwt.RegisteredClaims
}

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("expired token")
)

func GenereateAccessToken(secret []byte, issuedAt time.Time, tokenTTL time.Duration, userID string ) (string, error) {
	claims := CustomClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: userID,
			IssuedAt: jwt.NewNumericDate(issuedAt),			
			ExpiresAt: jwt.NewNumericDate(issuedAt.Add(tokenTTL)),			
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString(secret)
	if err != nil {
		return "", fmt.Errorf("fail to sign token: %w", err)
	}

	return signedToken, nil
}

func validateAccessToken(secretKey []byte, tokenString string) (*AuthUser, error) {
	claims := &CustomClaims{}
		
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("metode signing tidak sesuai: %v", t.Header["alg"])
		}
		return secretKey, nil
	})

	if err != nil {
		return nil, fmt.Errorf("fail to parse token: %w", err)
	}

	if !token.Valid {
		return nil, ErrInvalidToken
	}

	return &AuthUser{
		ID: claims.Subject,
	}, nil
}