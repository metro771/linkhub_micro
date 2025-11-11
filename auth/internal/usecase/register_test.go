package usecase_test

import (
	"auth/internal/domain"
	"auth/internal/usecase"
	"context"
	"testing"
)

func Test_Register(t *testing.T) {
	type testCase_reg struct {
		name      string
		email     string
		password  string
		setupRepo func() *mockRepo
		wantErr   bool
	}

	tests := []testCase_reg{
		{
			name:     "succesful registration",
			email:    "example@gmail.com",
			password: "pass999",
			setupRepo: func() *mockRepo {
				return &mockRepo{
					users: make(map[string]*domain.User),
				}
			},
			wantErr: false,
		},
		{
			name:     "empty fields",
			email:    "",
			password: "",
			setupRepo: func() *mockRepo {
				return &mockRepo{
					users: make(map[string]*domain.User),
				}
			},
			wantErr: true,
		},
		{
			name:     "nil fields",
			email:    "",
			password: "pass777",
			setupRepo: func() *mockRepo {
				return &mockRepo{
					users: make(map[string]*domain.User),
				}
			},
			wantErr: true,
		},
	}
	for _, tst := range tests {
		t.Run(tst.name, func(t *testing.T) {
			repo := tst.setupRepo()
			jwt := mockJWT{}
			svc := usecase.NewAuthService(repo, &jwt)

			if err := svc.Register(context.Background(), tst.email, tst.password); err != nil {
				t.Fatalf("%s error:%v", tst.name, err)
			}
		})

	}
}
