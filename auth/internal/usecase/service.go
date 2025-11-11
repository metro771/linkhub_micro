package usecase

import (
	"auth/internal/domain"
	"auth/pkg/hashe"
	jwtutil "auth/pkg/jwt"
	"context"
	"log/slog"
)

type AuthService struct {
	repo Repository
	jwt  JWTinterface
}

func NewAuthService(repo Repository, jwt JWTinterface) *AuthService {
	return &AuthService{
		repo: repo,
		jwt:  jwt,
	}
}

func (a *AuthService) Register(ctx context.Context, email, password string) error {
	hashed, err := hashe.GenerateHashe(password)
	if err != nil {
		slog.Error("password hashing error:", "error", err)
		return err
	}
	user := &domain.User{
		Email:    email,
		Password: string(hashed),
	}
	if err := a.repo.CreateUser(ctx, user); err != nil {
		slog.Error("creating user error:", "error", err)
		return err
	}
	return nil
}

func (a *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := a.repo.FindByEmail(ctx, email)
	if err != nil {
		slog.Error("FindByEmail error:", "error", err)
		return "", err
	}

	if err := hashe.Compare(user.Password, password); err != nil {
		slog.Error("Password compare error:", "error", err)
		return "", err
	}

	token, err := a.jwt.Generate(email)
	if err != nil {
		slog.Error("JWT generate error:", "error", err)
		return "", err
	}

	return token, nil
}

func (a *AuthService) Verify(ctx context.Context, token string) error {
	if token == "" {
		return jwtutil.ErrInvalidToken
	}

	claims, err := a.jwt.ParseClaims(token)
	if err != nil {
		slog.Error("jwt parsing error:", "error", err)
		return err
	}

	_, err = a.repo.FindByEmail(ctx, claims.Subject)
	if err != nil {
		slog.Error("cant find user by email:", "error", err)
		return err
	}
	return nil
}
