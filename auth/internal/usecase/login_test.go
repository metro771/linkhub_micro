package usecase_test

import (
	"auth/internal/domain"
	"auth/internal/usecase"
	"auth/pkg/hashe"
	"context"
	"testing"
)

func Test_loginService(t *testing.T) {
	type testCase struct {
		name      string
		email     string
		password  string
		setupRepo func() *mockRepo
		wantErr   bool
	}

	tests := []testCase{
		{
			name:     "Succesfulд login",
			email:    "forTest@gmail.com",
			password: "password777",
			setupRepo: func() *mockRepo {
				hashed, _ := hashe.GenerateHashe("password777")
				return &mockRepo{
					users: map[string]*domain.User{
						"forTest@gmail.com": {
							Email:    "forTest@gmail.com",
							Password: string(hashed),
						},
					},
				}
			},
			wantErr: false,
		},

		{
			name:     "Unknown user",
			email:    "unknown@gmail.com",
			password: "pass999",
			setupRepo: func() *mockRepo {
				return &mockRepo{users: make(map[string]*domain.User)}
			},
			wantErr: true,
		},
		{
			name:     "empty fields",
			email:    "",
			password: "",
			setupRepo: func() *mockRepo {
				return &mockRepo{users: map[string]*domain.User{
					"example": {
						Email:    "notEmpty",
						Password: "notEmpty",
					},
				}}
			},
			wantErr: true,
		},
	}

	for _, tst := range tests {
		t.Run(tst.name, func(t *testing.T) {
			repo := tst.setupRepo()
			jwt := &mockJWT{}
			svc := usecase.NewAuthService(repo, jwt)

			token, err := svc.Login(context.Background(), tst.email, tst.password)

			if (err != nil) != tst.wantErr {
				t.Errorf("[%s] unexpected error: got %v, wantErr=%v", tst.name, err, tst.wantErr)
			}

			if !tst.wantErr && token == "" {
				t.Errorf("[%s] expected non-empty token", tst.name)
			}

		})
	}
}
