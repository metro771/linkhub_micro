package delivery_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	delivery "github.com/metro771/linkhub/internal/delivery/http"
)

// ///Registration Test
func Test_RegisterHandler(t *testing.T) {
	app := fiber.New()
	svc := &mockService{}
	client := &mockGrpcClient{
		shouldFail: false,
	}

	router := delivery.NewRouter(app, svc, client)
	router.Register()

	body := struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}{
		Email:    "email@test.com",
		Password: "password123",
	}

	data, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/register", bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("response error:%v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("excepted 201,got:%d", resp.StatusCode)
	}

}

// ///Login Test
func Test_LoginHandler(t *testing.T) {
	app := fiber.New()
	svc := &mockService{}
	client := &mockGrpcClient{
		shouldFail: false,
	}

	router := delivery.NewRouter(app, svc, client)
	router.Register()

	body := struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}{
		Email:    "email@test.com",
		Password: "password123",
	}

	data, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/login", bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("response error:%v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("excepted 201,got:%d", resp.StatusCode)
	}

}
