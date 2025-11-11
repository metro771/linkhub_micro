package grpc_test

import (
	"auth/internal/delivery/grpc"
	authpb "auth/proto"
	"context"
	"errors"
	"testing"
)

type mockAuthService struct {
	registerErr error
	loginErr    error
	verifyErr   error
	token       string
}

func (m *mockAuthService) Login(ctx context.Context, email, password string) (string, error) {
	if m.loginErr != nil {
		return "", m.loginErr
	}
	return "token555", nil
}

func (m *mockAuthService) Register(ctx context.Context, email, password string) error {
	return m.registerErr
}

func (m *mockAuthService) Verify(ctx context.Context, token string) error {
	if token != m.token {
		return m.verifyErr
	}
	return nil
}

func Test_Login(t *testing.T) {
	tests := []struct {
		name    string
		svc     *mockAuthService
		req     *authpb.LoginRequest
		wantErr bool
	}{
		{
			name: "succesful login",
			svc: &mockAuthService{
				loginErr: nil,
				token:    "token555",
			},
			req: &authpb.LoginRequest{
				Email:    "test@gmail.com",
				Password: "pass777",
			},
			wantErr: false,
		},
		{
			name: "empty field",
			svc: &mockAuthService{
				loginErr: errors.New("empty fields"),
			},
			req: &authpb.LoginRequest{
				Email:    "",
				Password: "pass999",
			},
			wantErr: true,
		},
	}
	for _, tst := range tests {
		t.Run(tst.name, func(t *testing.T) {
			svc := tst.svc
			server := grpc.NewAuthServer(svc)
			resp, err := server.Login(context.Background(), tst.req)

			if (err != nil) != tst.wantErr {
				t.Errorf("[%s] unexpected err=%v, wantErr=%v", tst.name, err, tst.wantErr)
			}

			if !tst.wantErr {
				if resp == nil {
					t.Fatalf("[%s] expected non-nil response", tst.name)
				}

				if svc.token != "" && svc.token != resp.Token {
					t.Errorf("[%s] expected token=%s, got=%s", tst.name, svc.token, resp.Token)
				}
			}
		})
	}
}

func Test_Register(t *testing.T) {
	tests := []struct {
		name    string
		svc     *mockAuthService
		req     *authpb.RegisterRequest
		wantErr bool
	}{
		{
			name: "succesfull registration",
			svc:  &mockAuthService{},
			req: &authpb.RegisterRequest{
				Email:    "example@gmail.com",
				Password: "pass999",
			},
			wantErr: false,
		},
		{
			name: "empty fields",
			svc: &mockAuthService{
				registerErr: errors.New("empty fields"),
			},
			req: &authpb.RegisterRequest{
				Email:    "",
				Password: "pass999",
			},
			wantErr: true,
		},
	}
	for _, tst := range tests {
		t.Run(tst.name, func(t *testing.T) {
			svc := tst.svc
			server := grpc.NewAuthServer(svc)

			_, err := server.Register(context.Background(), tst.req)
			if (err != nil) != tst.wantErr {
				t.Fatalf("error:%v", err)
			}

		})

	}
}

func Test_Verify(t *testing.T) {
	tests := []struct {
		name    string
		svc     *mockAuthService
		req     *authpb.VerifyRequest
		wantErr bool
	}{
		{
			name: "success",
			svc: &mockAuthService{
				verifyErr: nil,
				token:     "token555",
			},
			req: &authpb.VerifyRequest{
				Token: "token555",
			},
			wantErr: false,
		}, {
			name: "incorrect token",
			svc: &mockAuthService{
				verifyErr: errors.New("incorrect token"),
				token:     "token777",
			},
			req: &authpb.VerifyRequest{
				Token: "token555",
			},
			wantErr: true,
		},
		{
			name: "missing token",
			svc: &mockAuthService{
				verifyErr: errors.New("missing error"),
				token:     "",
			},
			req: &authpb.VerifyRequest{
				Token: "token555",
			},
			wantErr: true,
		},
	}
	for _, tst := range tests {
		t.Run(tst.name, func(t *testing.T) {
			svc := tst.svc
			server := grpc.NewAuthServer(svc)

			_, err := server.Verify(context.Background(), tst.req)
			if (err != nil) != tst.wantErr {
				t.Fatalf("error:%v", err)
			}
		})

	}
}
