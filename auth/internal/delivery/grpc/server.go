package grpc

import (
	"auth/internal/domain"
	jwtutil "auth/pkg/jwt"
	authpb "auth/proto"
	"context"
)

type AuthServer struct {
	authpb.UnimplementedAuthServiceServer
	service AuthServiceInterface
}

type AuthServiceInterface interface {
	Login(ctx context.Context, email string, password string) (string, error)
	Register(ctx context.Context, email string, password string) error
	Verify(ctx context.Context, token string) error
}

func NewAuthServer(service AuthServiceInterface) *AuthServer {
	return &AuthServer{
		service: service,
	}
}

func (a *AuthServer) Register(ctx context.Context, req *authpb.RegisterRequest) (*authpb.RegisterResponse, error) {
	if req.GetEmail() == "" || req.GetPassword() == "" {
		return nil, domain.ErrInvalidCredentials
	}

	err := a.service.Register(ctx, req.GetEmail(), req.GetPassword())
	if err != nil {
		return nil, err
	}
	return &authpb.RegisterResponse{UserId: "ok"}, nil
}

func (a *AuthServer) Login(ctx context.Context, req *authpb.LoginRequest) (*authpb.LoginResponse, error) {
	if req.GetEmail() == "" || req.GetPassword() == "" {
		return nil, domain.ErrInvalidCredentials
	}

	token, err := a.service.Login(ctx, req.GetEmail(), req.GetPassword())
	if err != nil {
		return nil, err
	}
	return &authpb.LoginResponse{Token: token}, nil
}

func (a *AuthServer) Verify(ctx context.Context, req *authpb.VerifyRequest) (*authpb.VerifyResponse, error) {
	if req.GetToken() == "" {
		return &authpb.VerifyResponse{
			Valid: false,
		}, jwtutil.ErrInvalidToken
	}

	err := a.service.Verify(ctx, req.GetToken())
	if err != nil {
		return &authpb.VerifyResponse{
			Valid: false,
		}, err
	}

	return &authpb.VerifyResponse{
		Valid: true,
	}, nil

}
