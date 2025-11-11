package usecase_test

import (
	"auth/internal/domain"
	jwtutil "auth/pkg/jwt"
	"context"
	"errors"

	"github.com/golang-jwt/jwt/v5"
)

type mockRepo struct {
	users map[string]*domain.User
	err   error
}

func (m *mockRepo) CreateUser(ctx context.Context, user *domain.User) error {
	if m.err != nil {
		return m.err
	}
	m.users[user.Email] = user
	return nil
}

func (m *mockRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	if email == "" {
		return nil, errors.New("empty email")
	}
	user, ok := m.users[email]
	if !ok {
		return nil, errors.New("user  not found")
	}
	return user, nil
}

// ////
type mockJWT struct{}

func (m *mockJWT) Generate(email string) (string, error) {
	return "token555", nil
}

func (m *mockJWT) ParseClaims(tokenStr string) (*jwt.RegisteredClaims, error) {
	if tokenStr == "token555" {
		return &jwt.RegisteredClaims{
			Subject: "test@gmail.com",
		}, nil
	}
	return nil, jwtutil.ErrInvalidToken
}
