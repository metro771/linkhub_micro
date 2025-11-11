package authclient

import (
	"context"
	"fmt"
	"log"
	"log/slog"

	authpb "github.com/metro771/linkhub/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// AuthClient — обёртка над gRPC клиентом auth-сервиса
type AuthClient struct {
	client authpb.AuthServiceClient
	conn   *grpc.ClientConn
}

// NewAuthClient — создаёт новое gRPC соединение с auth-сервисом
func NewAuthClient(addr string) *AuthClient {
	conn, err := grpc.Dial(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		slog.Error("NewAuthClient error ", "error", err)
		panic(fmt.Errorf("authclient: can't connect to auth service (%s): %w", addr, err))
	}

	client := authpb.NewAuthServiceClient(conn)
	log.Printf("connected to auth gRPC: %s\n", addr)

	return &AuthClient{
		client: client,
		conn:   conn,
	}
}

func (a *AuthClient) Register(ctx context.Context, email, password string) error {
	_, err := a.client.Register(ctx, &authpb.RegisterRequest{
		Email:    email,
		Password: password,
	})
	return err
}

func (a *AuthClient) Login(ctx context.Context, email, password string) (string, error) {
	resp, err := a.client.Login(ctx, &authpb.LoginRequest{
		Email:    email,
		Password: password,
	})
	if err != nil {
		return "", fmt.Errorf("authclient login error: %w", err)
	}
	if resp == nil {
		return "", fmt.Errorf("authclient login response is nil")
	}
	return resp.GetToken(), nil
}

func (a *AuthClient) Verify(ctx context.Context, token string) error {
	resp, err := a.client.Verify(ctx, &authpb.VerifyRequest{Token: token})
	if err != nil {
		return fmt.Errorf("authclient verify error: %w", err)
	}
	if !resp.Valid {
		return fmt.Errorf("no valid token")
	}
	return nil
}

func (a *AuthClient) Close() error {
	return a.conn.Close()
}
