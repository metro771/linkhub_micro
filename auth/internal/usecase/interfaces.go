package usecase

import (
	"auth/internal/domain"
	"context"

	"github.com/golang-jwt/jwt/v5"
)

type Repository interface {
	CreateUser(ctx context.Context, user *domain.User) error
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
}

type JWTinterface interface {
	Generate(email string) (string, error)
	ParseClaims(tokenStr string) (*jwt.RegisteredClaims, error)
}
